window.lessons.push(
  {
    id: "passkeys", layer: 3, term: "Passkey · WebAuthn",
    source: "https://github.com/anaregdesign/flint/blob/main/docs/external-specification.md#passkey-sign-in",
    copy: {
      ja: [
        "指紋でログインすると、Flint に何が届く？",
        "指紋の照合は端末の中で済みます。Flint に届くのは、登録したパスキーを使って今回のログインを承認したことを示す電子署名付きの応答です。",
        "Flint のログイン画面でパスキーを選び、指をセンサーに当てます。選んだパスキーでアカウントがわかるので、メールアドレスの入力は不要です。",
        "WebAuthn では、Flint が毎回新しい値（challenge）を発行し、登録済みの公開鍵で応答の署名を検証します。ログインの確定と同時に challenge を使用済みにするため、前回の応答は使い回せません。"
      ],
      en: [
        "What does Flint receive when you sign in with a fingerprint?",
        "Your device checks your fingerprint locally. Flint receives a signed response showing that you approved this sign-in with a registered passkey.",
        "On the Flint sign-in page, choose a passkey and touch the sensor. The passkey identifies your account, so you can skip typing your email address.",
        "With WebAuthn, Flint issues a fresh value called a challenge and verifies the signature on the response with the registered public key. Flint consumes the challenge in the same transaction that creates the session, so a previous response cannot be reused."
      ],
      es: [
        "¿Qué recibe Flint cuando inicias sesión con tu huella?",
        "Tu dispositivo comprueba la huella de forma local. Flint recibe una respuesta firmada que demuestra que aprobaste este inicio de sesión con una llave de acceso registrada.",
        "En la página de acceso de Flint eliges una llave de acceso y tocas el sensor. La llave identifica tu cuenta, así que puedes entrar sin escribir tu correo electrónico.",
        "Con WebAuthn, Flint genera un valor nuevo para cada intento, llamado desafío (challenge), y verifica la firma de la respuesta con la clave pública registrada. En la misma transacción que crea la sesión, Flint marca el desafío como usado. Así se evita reutilizar una respuesta anterior."
      ],
      ko: [
        "지문으로 로그인하면 Flint에 무엇이 전달될까요?",
        "지문은 기기 안에서 확인해요. Flint는 등록된 패스키로 이번 로그인을 승인했다는 전자 서명이 담긴 응답을 받아요.",
        "Flint 로그인 화면에서 패스키를 고른 뒤 센서에 손가락을 대요. 선택한 패스키로 계정을 알 수 있어서 이메일 주소를 입력할 필요가 없어요.",
        "WebAuthn을 사용할 때 Flint는 매번 새로운 값인 챌린지(challenge)를 발급하고 등록된 공개 키로 응답의 서명을 검증해요. 세션을 만드는 트랜잭션에서 챌린지도 사용 처리하므로 이전 응답을 다시 쓸 수 없어요."
      ],
      "zh-Hans": [
        "用指纹登录时，Flint 会收到什么？",
        "设备在本地核对指纹。Flint 收到一份带有数字签名的响应，证明你用已注册的通行密钥批准了这次登录。",
        "在 Flint 登录页选择通行密钥，再把手指放在传感器上。通行密钥可以确定要登录的账号，省去了输入邮箱地址的步骤。",
        "使用 WebAuthn 时，Flint 每次都会生成一个新的质询值（challenge），再用已注册的公钥验证响应的签名。Flint 在同一笔事务中创建会话并将质询值标记为已用，防止旧的响应被重复使用。"
      ],
      "zh-Hant": [
        "用指紋登入時，Flint 會收到什麼？",
        "裝置會在本機核對指紋。Flint 收到一份附有數位簽章的回應，證明你用已註冊的通行密鑰核准了這次登入。",
        "在 Flint 登入頁面選擇通行密鑰，再把手指放在感應器上。通行密鑰可以辨識要登入的帳號，省去輸入電子郵件地址的步驟。",
        "使用 WebAuthn 時，Flint 每次都會產生一個新的隨機值（challenge），再用已註冊的公開金鑰驗證回應的簽章。Flint 在同一筆交易中建立工作階段並將這個值標記為已用，避免先前的回應被重複使用。"
      ]
    },
    diagram: {
      ja: ["指紋は端末内で照合し、Flint には署名付きの応答を返します。","端末","指紋を照合して署名","公開鍵で署名を検証","毎回新しい challenge","署名付きの応答"],
      en: ["Your device checks your fingerprint locally and sends Flint a signed response.","Device","Check fingerprint and sign","Verify the signature with the public key","Fresh challenge","Signed response"],
      es: ["La huella se queda en tu dispositivo y Flint recibe una respuesta firmada.","Dispositivo","Comprueba la huella y firma","Verifica la firma con la clave pública","Nuevo desafío","Respuesta firmada"],
      ko: ["지문은 기기에서만 확인하고 Flint에는 서명된 응답을 보내요.","기기","지문 확인 후 서명","공개 키로 서명 검증","새 챌린지","서명된 응답"],
      "zh-Hans": ["指纹留在设备上，Flint 收到的是带签名的响应。","设备","核对指纹并签名","用公钥验证签名","新的质询值","带签名的响应"],
      "zh-Hant": ["指紋留在裝置上，Flint 收到的是附有簽章的回應。","裝置","核對指紋並簽署","用公開金鑰驗證簽章","新的隨機值","附有簽章的回應"]
    }
  },
  {
    id: "oidc", layer: 3, term: "OpenID Connect · iss · sub",
    source: "https://github.com/anaregdesign/flint/blob/main/docs/shared-issuer.md#identity-and-participation",
    copy: {
      ja: [
        "ログインできても編集できないのはなぜ？",
        "Flint はログイン時に本人確認を行います。これを認証と呼びます。そのアカウントにどの操作を許可するかはアプリが決めます。これを認可と呼びます。",
        "Flint でログインした後、アプリがあなたの権限を確認します。閲覧のみ許可されていれば、記事は読めても変更は保存できません。",
        "OpenID Connect（OIDC）では、アプリは検証済みの ID token にある発行元（iss）と利用者の識別子（sub）の組で会員記録を探します。メールアドレスは変わることがあるため、アドレスの一致だけでアカウントを結び付けてはいけません。"
      ],
      en: [
        "Why can I sign in but still be unable to edit?",
        "Flint tells the app which account signed in. That’s authentication. The app decides what that account can do. That’s authorization.",
        "After you sign in with Flint, the app checks your permissions. With read-only access, you can open an article but cannot save changes.",
        "With OpenID Connect (OIDC), the app looks up a local membership using the issuer (iss) and subject (sub) together from a verified ID token. Email addresses can change, so a matching address alone must never link two accounts."
      ],
      es: [
        "¿Por qué puedo iniciar sesión y aun así no puedo editar?",
        "Flint indica a la aplicación con qué cuenta has iniciado sesión. Eso es la autenticación. La aplicación decide qué acciones permite a esa cuenta. Eso es la autorización.",
        "Cuando entras con Flint, la aplicación comprueba tus permisos. Si solo tienes acceso de lectura, puedes abrir un artículo pero no guardar cambios.",
        "Con OpenID Connect (OIDC), la aplicación busca tu cuenta local combinando el emisor (iss) y el identificador de usuario (sub) del token de identidad verificado. Una dirección de correo puede cambiar. Nunca se deben vincular dos cuentas solo porque coincidan las direcciones."
      ],
      ko: [
        "로그인했는데도 수정할 수 없는 이유는 뭘까요?",
        "Flint가 어떤 계정으로 로그인했는지 앱에 알려 주는 과정을 인증이라고 해요. 앱이 그 계정에 어떤 작업을 허용할지 결정하는 과정은 인가라고 해요.",
        "Flint로 로그인하면 앱이 권한을 확인해요. 읽기 권한만 있으면 글을 열어 볼 수는 있지만 수정한 내용을 저장할 수는 없어요.",
        "OpenID Connect(OIDC)를 쓰는 앱은 검증한 ID 토큰에서 발급자(iss)와 사용자 식별자(sub)를 함께 가져와 자체 회원 기록을 찾아요. 이메일 주소는 바뀔 수 있으므로 주소가 같다는 이유만으로 계정을 연결하면 안 돼요."
      ],
      "zh-Hans": [
        "为什么登录成功了，还是不能编辑？",
        "Flint 告诉应用登录的是哪个账号，这叫身份认证。应用决定这个账号能进行哪些操作，这叫授权。",
        "用 Flint 登录后，应用会检查你的权限。有只读权限时，你可以打开文章，但无法保存修改。",
        "使用 OpenID Connect（OIDC）时，应用从验证过的 ID 令牌中取出签发方（iss）和用户标识符（sub），用两者的组合查找应用内的账号。邮箱地址可能会变，切勿仅凭地址相同就关联两个账号。"
      ],
      "zh-Hant": [
        "為什麼登入成功了，還是不能編輯？",
        "Flint 告訴應用程式登入的是哪個帳號，這叫身分驗證。應用程式決定這個帳號可以執行哪些操作，這叫授權。",
        "用 Flint 登入後，應用程式會檢查你的權限。如果只有讀取權限，你可以開啟文章，但無法儲存修改。",
        "使用 OpenID Connect（OIDC）時，應用程式從驗證過的 ID 權杖中取出核發者（iss）和使用者識別碼（sub），用兩者的組合查詢應用程式內的帳號。電子郵件地址可能會變，切勿只因地址相同就連結兩個帳號。"
      ]
    },
    diagram: {
      ja: ["アプリが ID token を検証し、iss と sub で特定した会員の権限を確認します。","Flint で認証","ID token","アプリで認可","記事を読む","変更を保存","許可","拒否"],
      en: ["The app verifies the ID token and uses iss and sub to look up the member’s permissions.","Flint authenticates","ID token","The app authorizes","Read article","Save changes","Allowed","Denied"],
      es: ["La aplicación verifica el token de identidad y usa iss y sub para consultar los permisos de la cuenta.","Flint autentica","Token de identidad","La aplicación autoriza","Leer el artículo","Guardar cambios","Permitido","Denegado"],
      ko: ["앱이 ID 토큰을 검증하고 iss와 sub로 회원을 찾아 권한을 확인해요.","Flint 인증","ID 토큰","앱의 인가","글 읽기","변경 사항 저장","허용","거부"],
      "zh-Hans": ["应用验证 ID 令牌，再用 iss 和 sub 查找账号并检查权限。","Flint 认证","ID 令牌","应用授权","阅读文章","保存修改","允许","拒绝"],
      "zh-Hant": ["應用程式驗證 ID 權杖，再用 iss 和 sub 查詢帳號並檢查權限。","Flint 驗證身分","ID 權杖","應用程式授權","閱讀文章","儲存修改","允許","拒絕"]
    }
  },
  {
    id: "outbox", layer: 3, term: "Transactional outbox · Tick · Push",
    source: "https://github.com/anaregdesign/flint/blob/main/docs/worker.md#job-and-outbox",
    copy: {
      ja: [
        "登録の途中でサーバーが止まったら、確認メールはどうなる？",
        "Flint は登録の申し込みと「確認メールを送る」という仕事を Flashlight にまとめて保存します。保存の直後にサーバーが止まっても、別のプログラム（Worker）が仕事を見つけられます。",
        "Whistle から定期的な合図（Tick）が届くと、Worker は送信時刻を迎えた仕事を探し、その仕事を識別する情報を Whistle に渡します。Whistle がその情報を Push で届けると、受け取った Worker が送信条件を確認してメールを送ります。",
        "この設計を transactional outbox と呼びます。Flashlight の1回の Apply で申し込みと送信予定が一緒に確定します。メールの送信はその後なので、送信結果が失われると同じメールが再び届くことがあります。確認リンクは一度だけ使えます。"
      ],
      en: [
        "What happens to the confirmation email if the server stops during signup?",
        "Flint saves the signup request and the task of sending the email together in Flashlight. Even if the server stops just after the save, a separate program called a Worker can find the task.",
        "A periodic signal from Whistle (a Tick) prompts a Worker to look for due tasks and publish a reference to each one. Whistle delivers that reference by HTTP Push. The receiving Worker checks that the task is still eligible and sends the email.",
        "This pattern is called a transactional outbox. One Flashlight Apply commits the signup request and the mail task together. Sending the email happens later. If the result is lost, a retry can deliver the same email twice. The confirmation link works only once."
      ],
      es: [
        "¿Qué pasa con el correo de confirmación si el servidor se detiene durante el registro?",
        "Flint guarda en Flashlight la solicitud de registro y la tarea de enviar el correo en una sola operación. Aunque el servidor se detenga justo después, otro programa llamado Worker puede encontrar la tarea.",
        "Una señal periódica de Whistle (Tick) hace que un Worker busque las tareas listas para su ejecución y publique una referencia a cada una. Whistle entrega la referencia mediante HTTP Push. El Worker que la recibe comprueba que el envío sigue autorizado y manda el correo.",
        "Este patrón se conoce como transactional outbox. Una llamada a Apply de Flashlight confirma la solicitud y la tarea juntas. El envío se realiza después. Si se pierde el resultado, un reintento puede hacer que recibas el correo dos veces. El enlace de confirmación solo se puede usar una vez."
      ],
      ko: [
        "가입 도중 서버가 멈추면 확인 메일은 어떻게 될까요?",
        "Flint는 가입 신청과 확인 메일 발송 작업을 Flashlight에 함께 저장해요. 저장 직후 서버가 멈춰도 Worker라는 별도 프로그램이 작업을 찾을 수 있어요.",
        "Whistle이 보내는 주기적인 신호(Tick)를 받으면 Worker는 처리할 때가 된 작업을 찾아 각각의 참조 정보를 Whistle에 보내요. Whistle이 이 정보를 HTTP Push로 전달하면 이를 받은 Worker가 발송 조건을 다시 확인하고 메일을 보내요.",
        "이 설계를 transactional outbox라고 해요. Flashlight의 Apply 한 번으로 가입 신청과 발송 작업을 함께 확정해요. 메일은 나중에 보내므로 발송 결과를 받지 못해 재시도하면 같은 메일이 두 번 올 수 있어요. 확인 링크는 한 번만 쓸 수 있어요."
      ],
      "zh-Hans": [
        "注册时服务器停了，确认邮件怎么办？",
        "Flint 把注册申请和发送确认邮件的任务一起存入 Flashlight。即使服务器刚保存完就停了，另一个叫 Worker 的程序也能找到这项任务。",
        "收到 Whistle 的定时信号（Tick）后，Worker 会找出该处理的任务，把每项任务的引用发布到 Whistle。Whistle 通过 HTTP Push 投递引用。收到引用的 Worker 再次核对发送条件，然后发出邮件。",
        "这种设计叫事务性发件箱（transactional outbox）。Flashlight 的一次 Apply 同时提交注册申请和发信任务。邮件稍后才会发出，如果发送结果丢失，重试可能让你收到两封相同的邮件。确认链接只能使用一次。"
      ],
      "zh-Hant": [
        "註冊時伺服器停了，確認信怎麼辦？",
        "Flint 會把註冊申請和寄送確認信的工作一起存入 Flashlight。即使伺服器剛存完就停了，另一個叫 Worker 的程式也能找到這項工作。",
        "收到 Whistle 的定時訊號（Tick）後，Worker 會找出已到處理時間的工作，把每項工作的參照資訊發佈到 Whistle。Whistle 透過 HTTP Push 傳送這些資訊。收到參照資訊的 Worker 會再次核對寄送條件，然後寄出郵件。",
        "這種設計稱為交易式寄件匣（transactional outbox）。Flashlight 的一次 Apply 同時提交註冊申請和寄信工作。郵件稍後才會寄出，如果寄送結果遺失，重試可能讓你收到兩封相同的郵件。確認連結只能使用一次。"
      ]
    },
    diagram: {
      ja: ["登録申請と送信予定が一緒に残るので、後から Worker が送信を続けられます。","1回の Apply","登録申請","確認メールの送信予定","保存直後に Flint Server が停止","期限を迎えた仕事を探し、参照情報を Whistle に渡す","送信条件を確認してメールを送る"],
      en: ["Saving both records together lets a Worker pick up the mail task after a crash.","One Apply","Signup request","Confirmation email task","Flint Server stops after saving","Find due tasks and publish references to Whistle","Check eligibility and send the email"],
      es: ["Al guardar ambos registros juntos, el Worker puede retomar el envío después del fallo.","Una sola llamada a Apply","Solicitud de registro","Tarea de enviar el correo","Flint Server se detiene tras guardar","Busca las tareas listas y publica sus referencias en Whistle","Verifica las condiciones y envía el correo"],
      ko: ["가입 신청과 발송 작업을 함께 저장해 두면 서버가 멈춰도 Worker가 이어서 처리할 수 있어요.","Apply 한 번","가입 신청","확인 메일 발송 작업","저장 직후 Flint Server 중단","처리할 때가 된 작업의 참조 정보를 Whistle에 전달","발송 조건을 확인하고 메일 발송"],
      "zh-Hans": ["注册申请和发信任务一起保存，即使服务器停止，Worker 也能继续处理。","一次 Apply","注册申请","发送确认邮件的任务","Flint Server 保存后立即停止","找出到期任务，把任务引用发给 Whistle","核对发送条件并发信"],
      "zh-Hant": ["註冊申請和寄信工作一起儲存，即使伺服器停止，Worker 也能繼續處理。","一次 Apply","註冊申請","寄送確認信的工作","Flint Server 儲存後立即停止","找出到期的工作，將參照資訊傳給 Whistle","核對寄送條件並寄信"]
    }
  }
);
