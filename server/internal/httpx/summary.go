package httpx

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"swippay/server/internal/mailer"
	"swippay/server/internal/store"
)



var dhakaZone = time.FixedZone("Asia/Dhaka", 6*60*60)



func summaryDateWindow(now time.Time) (time.Time, time.Time, string) {
	local := now.In(dhakaZone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, dhakaZone)
	start := today.AddDate(0, 0, -1)
	return start, today, start.Format("2006-01-02")
}



func dailySummaryMail(summary store.DailySummary, publicURL string) (string, string) {
	dashboard := strings.TrimRight(publicURL, "/") + "/dashboard"
	subject := fmt.Sprintf("SwipPay daily summary for %s", summary.Date)
	body := fmt.Sprintf(
		"SwipPay daily summary for %s\n\n"+
			"Verified payments: %d (Tk %s)\n"+
			"Under review: %d\n"+
			"Rejected: %d\n"+
			"Suspicious: %d\n"+
			"Offline phones: %d\n\n"+
			"Open the dashboard:\n%s\n\n"+
			"----------------------------------------\n\n"+
			"%s তারিখের SwipPay দৈনিক সারসংক্ষেপ\n\n"+
			"যাচাই হয়েছে: %dটি (৳ %s)\n"+
			"পর্যালোচনায় আছে: %dটি\n"+
			"প্রত্যাখ্যাত: %dটি\n"+
			"সন্দেহজনক: %dটি\n"+
			"অফলাইন ফোন: %dটি\n\n"+
			"ড্যাশবোর্ড খুলুন:\n%s\n",
		summary.Date,
		summary.VerifiedCount, formatTaka(summary.VerifiedAmountPaisa),
		summary.UnderReview, summary.Rejected, summary.Suspicious, summary.OfflineDevices,
		dashboard,
		summary.Date,
		summary.VerifiedCount, formatTaka(summary.VerifiedAmountPaisa),
		summary.UnderReview, summary.Rejected, summary.Suspicious, summary.OfflineDevices,
		dashboard,
	)
	return subject, body
}





func (s *Server) sendDailySummaries(ctx context.Context) {
	recipients, err := s.store.AlertRecipients(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("daily summary recipients: %v", err)
		}
		return
	}
	start, end, date := summaryDateWindow(time.Now())
	for _, recipient := range recipients {
		if ctx.Err() != nil {
			return
		}
		claimed, err := s.store.ClaimDailySummary(ctx, recipient.MerchantID, date)
		if err != nil {
			log.Printf("daily summary claim: %v", err)
			continue
		}
		if !claimed {
			continue
		}
		summary, err := s.store.DailySummaryFor(ctx, recipient.MerchantID, start, end)
		if err != nil {
			log.Printf("daily summary query: %v", err)
			_ = s.store.ReleaseDailySummary(ctx, recipient.MerchantID, date)
			continue
		}
		summary.Date = date
		subject, body := dailySummaryMail(summary, s.cfg.PublicURL)
		if err := s.mail.Send(ctx, recipient.Email, subject, body); err != nil {
			if !errors.Is(err, mailer.ErrNotConfigured) {
				log.Printf("send daily summary: %v", err)
			}
			_ = s.store.ReleaseDailySummary(ctx, recipient.MerchantID, date)
			continue
		}
	}
}



func (s *Server) runDailySummaries(ctx context.Context) {
	s.sendDailySummaries(ctx)
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.sendDailySummaries(ctx)
		}
	}
}
