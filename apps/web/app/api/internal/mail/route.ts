import { createHash, timingSafeEqual } from "node:crypto";
import { connect as tlsConnect } from "node:tls";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";
export const maxDuration = 30;

/**
 * Internal mail relay. The API host (Render) blocks outbound SMTP ports on its
 * free plan, so the API calls this route over HTTPS with a shared secret and
 * this route talks to the mailbox relay. The route is not a public mail form:
 * without the exact secret it answers 401 and sends nothing.
 */

const MAX_BODY = 20_000;

function secretMatches(given: string, expected: string): boolean {
  const a = createHash("sha256").update(given).digest();
  const b = createHash("sha256").update(expected).digest();
  return timingSafeEqual(a, b);
}

function cleanHeader(value: string): string | null {
  const trimmed = value.trim();
  if (!trimmed || /[\r\n]/.test(trimmed)) return null;
  return trimmed;
}

function envelopeAddress(from: string): string {
  const open = from.lastIndexOf("<");
  const close = from.indexOf(">", open);
  if (open >= 0 && close > open) return from.slice(open + 1, close).trim();
  return from.trim();
}

function encodeSubject(subject: string): string {
  // Keep plain ASCII subjects as they are; encode anything else as RFC 2047 so
  // mail clients do not misread Bangla or other non-ASCII text.
  if (/^[\x20-\x7e]*$/.test(subject)) return subject;
  return `=?UTF-8?B?${Buffer.from(subject, "utf8").toString("base64")}?=`;
}

function dotStuff(message: string): string {
  return message.replace(/(^|\r\n)\./g, "$1..");
}

class SMTPClient {
  private buffer = "";
  private wake: (() => void) | null = null;
  private failure: Error | null = null;
  private ended = false;

  constructor(private socket: ReturnType<typeof tlsConnect>) {
    socket.setEncoding("utf8");
    socket.on("data", (chunk: string) => {
      this.buffer += chunk;
      this.wake?.();
    });
    socket.on("error", (error: Error) => {
      this.failure = error;
      this.wake?.();
    });
    socket.on("close", () => {
      this.ended = true;
      this.wake?.();
    });
  }

  private async readLine(): Promise<string> {
    for (;;) {
      const newline = this.buffer.indexOf("\n");
      if (newline >= 0) {
        const line = this.buffer.slice(0, newline + 1);
        this.buffer = this.buffer.slice(newline + 1);
        return line.replace(/\r?\n$/, "");
      }
      if (this.failure) throw this.failure;
      if (this.ended) throw new Error("SMTP connection closed early");
      await new Promise<void>((resolve) => {
        this.wake = resolve;
      });
      this.wake = null;
    }
  }

  async reply(): Promise<{ code: number; lines: string[] }> {
    const lines: string[] = [];
    for (;;) {
      const line = await this.readLine();
      lines.push(line);
      const code = Number(line.slice(0, 3));
      if (!Number.isFinite(code)) throw new Error(`SMTP reply was not a code: ${line}`);
      if (line.length === 3 || line[3] === " ") return { code, lines };
    }
  }

  async send(line: string, expected: number): Promise<void> {
    this.socket.write(line + "\r\n");
    const reply = await this.reply();
    if (reply.code !== expected) {
      throw new Error(`SMTP step failed (${reply.code}): ${reply.lines.join(" ")}`);
    }
  }

  async sendData(message: string): Promise<void> {
    this.socket.write(dotStuff(message) + "\r\n.\r\n");
    const reply = await this.reply();
    if (reply.code !== 250) {
      throw new Error(`SMTP DATA failed (${reply.code}): ${reply.lines.join(" ")}`);
    }
  }
}

async function sendMail(to: string, subject: string, text: string): Promise<void> {
  const host = process.env.PAYLIX_SMTP_HOST;
  const port = Number(process.env.PAYLIX_SMTP_PORT ?? "465");
  const username = process.env.PAYLIX_SMTP_USERNAME ?? "";
  const password = process.env.PAYLIX_SMTP_PASSWORD ?? "";
  const from = process.env.PAYLIX_MAIL_FROM;
  if (!host || !from) throw new Error("mail relay is not configured");
  if (port !== 465) {
    throw new Error("Vercel mail relay uses implicit TLS on port 465");
  }

  const socket = tlsConnect({
    host,
    port,
    servername: host,
    minVersion: "TLSv1.2",
    timeout: 10_000,
  });
  socket.on("timeout", () => socket.destroy(new Error("SMTP connection timed out")));
  await new Promise<void>((resolve, reject) => {
    socket.once("secureConnect", resolve);
    socket.once("error", reject);
  });
  const client = new SMTPClient(socket);
  try {
    const greeting = await client.reply();
    if (greeting.code !== 220) throw new Error(`SMTP greeting failed: ${greeting.lines.join(" ")}`);
    await client.send(`EHLO ${host}`, 250);
    if (username) {
      await client.send("AUTH LOGIN", 334);
      await client.send(Buffer.from(username, "utf8").toString("base64"), 334);
      await client.send(Buffer.from(password, "utf8").toString("base64"), 235);
    }
    await client.send(`MAIL FROM:<${envelopeAddress(from)}>`, 250);
    await client.send(`RCPT TO:<${to}>`, 250);
    await client.send("DATA", 354);
    const body = text.replace(/\r?\n/g, "\r\n");
    const message = [
      `From: ${from}`,
      `To: ${to}`,
      `Subject: ${encodeSubject(subject)}`,
      "MIME-Version: 1.0",
      "Content-Type: text/plain; charset=utf-8",
      "Content-Transfer-Encoding: 8bit",
      "",
      body,
    ].join("\r\n");
    await client.sendData(message);
    await client.send("QUIT", 221);
  } finally {
    socket.destroy();
  }
}

export async function POST(request: Request) {
  const expected = process.env.PAYLIX_MAIL_SECRET;
  const given = (request.headers.get("authorization") ?? "").replace(/^Bearer\s+/i, "");
  if (!expected || !given || !secretMatches(given, expected)) {
    return Response.json({ error: "not allowed" }, { status: 401 });
  }

  let input: { to?: unknown; subject?: unknown; text?: unknown };
  try {
    input = await request.json();
  } catch {
    return Response.json({ error: "invalid JSON" }, { status: 400 });
  }
  const to = typeof input.to === "string" ? cleanHeader(input.to) : null;
  const subject = typeof input.subject === "string" ? cleanHeader(input.subject) : null;
  const text = typeof input.text === "string" ? input.text : null;
  if (!to || !/^[^\s@<>]+@[^\s@<>]+$/.test(to) || to.length > 254) {
    return Response.json({ error: "invalid recipient" }, { status: 400 });
  }
  if (!subject || subject.length > 200) {
    return Response.json({ error: "invalid subject" }, { status: 400 });
  }
  if (text === null || text.length > MAX_BODY) {
    return Response.json({ error: "invalid message" }, { status: 400 });
  }

  try {
    await sendMail(to, subject, text);
    return Response.json({ ok: true });
  } catch (error) {
    const message = error instanceof Error ? error.message : "send failed";
    return Response.json({ error: message }, { status: 502 });
  }
}
