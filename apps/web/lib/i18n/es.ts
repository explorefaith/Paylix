import type { Dict } from "./core";

export const es: Dict = {
  "meta.title": "Paylix — Confirma que el pago es real antes de enviar.",
  "meta.description":
    "Paylix verifica los SMS de pago de bKash y Nagad para vendedores en línea de Bangladés. Independiente, nuevo y hecho para olvidar los mensajes originales.",

  "a11y.skip": "Ir al contenido",
  "a11y.mainNav": "Menú principal",
  "a11y.example": "Ejemplo de un SMS de pago convertido en datos verificados",

  "nav.features": "Funciones",
  "nav.how": "Cómo funciona",
  "nav.faq": "Preguntas",
  "nav.signin": "Entrar",
  "nav.start": "Empezar",
  "nav.download": "Descargar",
  "nav.language": "Idioma",

  "hero.eyebrow": "Verificación de pagos para vendedores",
  "hero.title": "Confirma que el pago es real antes de enviar.",
  "hero.lede":
    "Paylix lee los SMS de pago en el teléfono del propio vendedor y responde una pregunta a tu tienda: ¿llegó este pago, por este monto y con este TrxID?",
  "hero.ctaPrimary": "Crear una cuenta",
  "hero.ctaSecondary": "Ver cómo funciona",
  "hero.proof1": "Paylix no mueve dinero",
  "hero.proof2": "Los mensajes de OTP y PIN se quedan en el teléfono",
  "hero.caption": "Vista de la app · datos de ejemplo",

  "phone.greet": "Buenas tardes",
  "phone.verifiedToday": "Verificado hoy · ejemplo",
  "phone.notReal": "No es un pago real",
  "phone.verified": "Pago verificado",
  "phone.recent": "Reciente",
  "phone.exampleData": "Datos de ejemplo",
  "phone.waitingSender": "Esperando al remitente",
  "phone.waiting": "En espera",
  "phone.verifiedTag": "Verificado",
  "phone.tabHome": "Inicio",
  "phone.tabMessages": "Mensajes",
  "phone.tabSettings": "Ajustes",
  "phone.tabMore": "Más",

  "features.eyebrow": "Hecho para una sola tarea",
  "features.title": "Todo lo necesario. Nada más.",
  "features.lede":
    "Unas pocas herramientas para vendedores que envían cuando el dinero llega. Sin billetera, sin saldo, sin botón de pago.",
  "features.1.title": "Privado por diseño",
  "features.1.body":
    "El teléfono compara el remitente con tu lista permitida. Los mensajes de otros remitentes nunca salen del dispositivo.",
  "features.2.title": "Comprobación al instante",
  "features.2.body":
    "El monto y el TrxID se leen en el momento en que llega el mensaje de pago, sin captura de pantalla.",
  "features.3.title": "Una respuesta clara",
  "features.3.body":
    "Verificado, no encontrado, monto distinto o ya usado. Tu tienda recibe una respuesta corta y útil.",
  "features.4.title": "Listo para desarrolladores",
  "features.4.body":
    "Una API REST pequeña, claves con hash, emparejamiento de una sola vez y una lista CORS estricta.",

  "showcase.eyebrow": "Nuestra app",
  "showcase.title": "Potente en el móvil, cuidadosa con tus datos.",
  "showcase.lede":
    "Conecta el teléfono que ya llevas. La app muestra qué leyó, qué envió y qué guardó, en lenguaje sencillo.",
  "showcase.1": "Una lista de remitentes que tú controlas, no un escaneo de toda la bandeja.",
  "showcase.2": "Una notificación visible mientras el servicio funciona.",
  "showcase.3": "Una cola cifrada, para que una señal perdida no pierda un pago.",
  "showcase.4": "Los mensajes originales se borran del servidor a los 30 días.",
  "showcase.ctaPrimary": "Empezar con un teléfono",
  "showcase.ctaSecondary": "Leer los pasos",
  "mini.activity": "Actividad reciente",
  "mini.bkashPayment": "Pago de bKash",
  "mini.nagadPayment": "Pago de Nagad",
  "mini.allowlist": "Lista de remitentes",
  "mini.senders": "3 remitentes",
  "mini.previewNote": "Esta vista usa montos de ejemplo. No se muestran pagos reales.",
  "mini.smsSetup": "Configuración de SMS",
  "mini.onlyAllowed": "Solo remitentes permitidos",
  "mini.bkashSender": "Remitente de bKash",
  "mini.nagadSender": "Remitente de Nagad",
  "mini.otpPin": "OTP y PIN",
  "mini.inProgress": "En curso",
  "mini.dropped": "Descartado",
  "mini.droppedNote": "Los mensajes de OTP y PIN se descartan en este teléfono y nunca llegan a Paylix.",

  "stats.eyebrow": "Nuestro alcance, con honestidad",
  "stats.title": "Nuevo, y lo decimos abiertamente.",
  "stats.body":
    "Paylix está en desarrollo temprano. No publicamos cifras de clientes ni testimonios que aún no existen. Estos son los límites sobre los que está hecho el producto.",
  "stats.1": "Dinero en manos de Paylix",
  "stats.2": "Días antes de borrar el SMS original",
  "stats.3": "Datos leídos de un mensaje",

  "steps.eyebrow": "Cómo funciona",
  "steps.title": "Empieza en tres pasos pequeños.",
  "steps.lede":
    "Un emparejamiento de una sola vez, una lista estricta de remitentes y una comprobación tranquila antes de enviar.",
  "steps.1.title": "Conecta tu teléfono",
  "steps.1.body": "Escanea un código de una sola vez desde el panel. El código caduca en cinco minutos.",
  "steps.2.title": "Permite tus remitentes",
  "steps.2.body":
    "Añade los remitentes de bKash o Nagad en los que confías. Todo lo demás se queda en el teléfono.",
  "steps.3.title": "Empieza a verificar",
  "steps.3.body": "Tu tienda pregunta a la API y Paylix responde con el mensaje de tu teléfono.",

  "faq.eyebrow": "Preguntas frecuentes",
  "faq.title": "Preguntas frecuentes.",
  "faq.lede": "Respuestas cortas, incluidas las que mantienen honesto este producto.",
  "faq.1.q": "¿Paylix guarda mi dinero?",
  "faq.1.a":
    "No. Paylix nunca recibe, guarda ni transfiere dinero. El comprador te paga por bKash o Nagad. Paylix solo comprueba el mensaje de pago en tu teléfono.",
  "faq.2.q": "¿Son parte de bKash o Nagad?",
  "faq.2.a":
    "No. Paylix es independiente y no está afiliado a ninguno de los dos proveedores. Los nombres se usan solo para describir qué mensajes puede leer el software.",
  "faq.3.q": "¿La app lee todos mis SMS?",
  "faq.3.a":
    "No. La app de Android compara primero el remitente con tu lista permitida. Los mensajes de otros remitentes se quedan en el teléfono. Los mensajes de OTP y PIN se descartan en el teléfono. Los mensajes de pago se cifran en el servidor y se borran a los 30 días.",
  "faq.4.q": "¿Qué pasa si mi teléfono está sin conexión?",
  "faq.4.a":
    "La app guarda los mensajes permitidos en una cola cifrada y reintenta con espera creciente. Un pago aparece como no encontrado hasta que llega el mensaje.",
  "faq.5.q": "¿Paylix sirve para pedidos reales?",
  "faq.5.a":
    "Todavía no. Paylix está en desarrollo temprano y el lector no está confirmado hasta probar mensajes reales y anónimos. No lo uses como única comprobación antes de enviar.",
  "faq.support.title": "¿Aún tienes preguntas?",
  "faq.support.body": "Lee las notas de la API o abre un issue en GitHub. Respondemos en público.",
  "faq.support.cta": "Contactar soporte",

  "cta.eyebrow": "Empieza hoy",
  "cta.title": "¿Listo para comprobar un pago con calma?",
  "cta.body":
    "Crea una cuenta, conecta el teléfono de tu bolsillo y deja que tu tienda haga una pregunta clara antes de enviar.",
  "cta.primary": "Crear una cuenta",
  "cta.secondary": "Entrar",

  "footer.tagline": "Verificación de pagos para vendedores en línea de Bangladés.",
  "footer.disclaimer":
    "Paylix no está afiliado a bKash ni a Nagad. Paylix no mueve dinero.",
  "footer.product": "Producto",
  "footer.how": "Cómo funciona",
  "footer.questions": "Preguntas",
  "footer.dashboard": "Panel",
  "footer.elsewhere": "En otros sitios",
  "footer.github": "GitHub",
  "footer.facebook": "Facebook",
  "footer.policy": "Política",
  "footer.rights": "© 2026 Paylix",
  "footer.built": "Hecho en Bangladés. En desarrollo temprano.",

  "auth.loginTitle": "Entra en Paylix.",
  "auth.loginIntro": "Tus dispositivos, tu lista de remitentes y tus claves API te esperan.",
  "auth.registerTitle": "Crea tu cuenta.",
  "auth.registerIntro":
    "Una cuenta guarda tus dispositivos, remitentes permitidos y claves API. Paylix está en desarrollo temprano.",
  "auth.email": "Correo",
  "auth.password": "Contraseña",
  "auth.hint": "Usa al menos 12 caracteres. No se muestra nada dos veces.",
  "auth.networkError": "No se pudo llegar al servidor. Inténtalo otra vez.",
  "auth.working": "Procesando...",
  "auth.create": "Crear cuenta",
  "auth.signin": "Entrar",
  "auth.haveAccount": "¿Ya tienes cuenta? ",
  "auth.newHere": "¿Eres nuevo en Paylix? ",
  "auth.createLink": "Crear una cuenta",
};
