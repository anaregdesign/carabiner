const carabinerProject = {
  ja: [
    "共有コンピュート",
    "全文検索、ドキュメント DB、Job Queue で CPU とメモリを共有します。",
    "Carabiner は Searchlight、Flashlight、Whistle を一つのプロセスで動かします。アプリは同じ接続先で、必要な機能の API を呼び出せます。",
    "Carabiner は RPC のパスに応じて各サービスに処理を渡します。バックグラウンド処理を有効にすると、各サービスは一つの Camp worker pool を共有します。データは Hitch に残るので、Carabiner の台数を増やしても保存先は変わりません。"
  ],
  en: [
    "Shared compute",
    "Share CPU and memory across full-text search, a document database and a job queue.",
    "Carabiner runs Searchlight, Flashlight and Whistle in one process. An app can call each service’s API at the same address.",
    "Carabiner routes each RPC by its path. Services with background work enabled share one Camp worker pool. Hitch holds the data, so you can add Carabiner replicas without moving the records."
  ],
  es: [
    "Recursos de cómputo compartidos",
    "La búsqueda de texto completo, la base de datos documental y la cola de tareas comparten CPU y memoria.",
    "Carabiner ejecuta Searchlight, Flashlight y Whistle en un solo proceso. La aplicación puede llamar a la API de cada servicio desde una misma dirección.",
    "Carabiner dirige cada RPC al servicio que indica su ruta. Los servicios con tareas en segundo plano comparten un único grupo de workers de Camp. Hitch guarda los datos, así que puedes añadir réplicas de Carabiner sin mover los registros."
  ],
  ko: [
    "컴퓨팅 자원 공유",
    "전문 검색, 문서 DB, 작업 큐가 CPU와 메모리를 공유해요.",
    "Carabiner는 하나의 프로세스에서 Searchlight, Flashlight, Whistle을 실행해요. 앱은 같은 주소에서 각 서비스의 API를 호출할 수 있어요.",
    "Carabiner는 RPC 경로에 따라 해당 서비스에 요청을 전달해요. 백그라운드 작업을 실행하는 서비스들은 하나의 Camp worker pool을 공유해요. Hitch가 데이터를 보관하므로 Carabiner 인스턴스를 늘려도 데이터를 옮길 필요가 없어요."
  ],
  "zh-Hans": [
    "共享计算资源",
    "全文搜索、文档数据库和任务队列共享 CPU 和内存。",
    "Carabiner 在同一个进程中运行 Searchlight、Flashlight 和 Whistle。应用可以通过同一个地址调用各项服务的 API。",
    "Carabiner 根据 RPC 路径把请求交给对应的服务。启用后台任务的服务共用一个 Camp worker pool。数据保存在 Hitch 中，增加 Carabiner 实例时无需迁移数据。"
  ],
  "zh-Hant": [
    "共用運算資源",
    "全文搜尋、文件資料庫和工作佇列共用 CPU 和記憶體。",
    "Carabiner 在同一個處理程序中執行 Searchlight、Flashlight 和 Whistle。應用程式可以透過同一個位址呼叫各項服務的 API。",
    "Carabiner 依照 RPC 路徑將請求交給對應的服務。啟用背景工作的服務共用一個 Camp worker pool。資料儲存在 Hitch 中，增加 Carabiner 執行個體時無須搬移資料。"
  ]
};

window.lessons.push(
  {
    id: "compute", layer: 5, term: "RPC · Camp worker pool",
    source: "https://github.com/anaregdesign/carabiner/blob/main/README.md#configure-the-role",
    copy: {
      ja: [
        "3つのサービスはどのように計算資源を分け合う？",
        "Searchlight、Flashlight、Whistle を同じ Carabiner プロセスで動かすと、3つのサービスが CPU とメモリを共有します。バックグラウンド処理には、同時に使える実行枠をまとめて管理する Camp worker pool を使います。",
        "Searchlight のインデックス保守と Whistle の配信を同時に動かします。CARABINER_POOL_WORKERS=8 なら、このプロセス全体で Worker の実行枠は8つです。両方の処理で合わせて6枠を使っていれば、残りは2枠です。",
        "CARABINER_MODE で役割を選びます。serve はアプリからの呼び出し（RPC）のみ、worker は選択したバックグラウンド処理のみ、all は両方を担当します。RPC の同時受付数は各サービスが個別に制限します。pool のメモリ上限はタスクが申告した使用量に適用されるため、RPC やクライアントのメモリは別に確保します。"
      ],
      en: [
        "How do three services share computing resources?",
        "Searchlight, Flashlight and Whistle share CPU and memory when they run in one Carabiner process. A single Camp worker pool limits how many worker slots their background tasks can use at once.",
        "Run Searchlight index maintenance alongside Whistle delivery. Setting CARABINER_POOL_WORKERS=8 gives the whole process eight worker slots. If those tasks use six slots between them, two remain available.",
        "Set CARABINER_MODE to serve for app requests (RPCs), worker for selected background tasks, or all for both. Each service sets its own limits on concurrent RPCs. The pool’s memory limit covers the costs declared by tasks. Budget separately for RPCs and clients."
      ],
      es: [
        "¿Cómo comparten los tres servicios los recursos de cómputo?",
        "Searchlight, Flashlight y Whistle comparten CPU y memoria cuando se ejecutan en un mismo proceso de Carabiner. Un único grupo de workers de Camp limita cuántas plazas pueden ocupar a la vez las tareas en segundo plano.",
        "Ejecuta el mantenimiento de índices de Searchlight y la entrega de mensajes de Whistle en paralelo. Con CARABINER_POOL_WORKERS=8, el proceso dispone de ocho plazas para workers. Si ambas tareas ocupan seis en total, quedan dos libres.",
        "Elige el valor de CARABINER_MODE según la función del proceso. Usa serve para las solicitudes de la aplicación (RPC), worker para las tareas en segundo plano que selecciones o all para ambas funciones. Cada servicio limita sus propias RPC simultáneas. El límite de memoria del grupo cubre el consumo declarado por las tareas. Reserva memoria aparte para las RPC y los clientes."
      ],
      ko: [
        "세 서비스는 컴퓨팅 자원을 어떻게 나눠 쓸까요?",
        "Searchlight, Flashlight, Whistle을 하나의 Carabiner 프로세스에서 실행하면 CPU와 메모리를 공유해요. 백그라운드 작업이 동시에 사용할 수 있는 Worker 슬롯 수는 하나의 Camp worker pool에서 관리해요.",
        "Searchlight의 인덱스 관리 작업과 Whistle의 메시지 전달 작업을 함께 실행해요. CARABINER_POOL_WORKERS=8로 설정하면 프로세스 전체에 Worker 슬롯이 8개 있어요. 두 작업이 합쳐서 6개를 사용 중이라면 2개가 남아요.",
        "CARABINER_MODE로 프로세스의 역할을 선택해요. serve는 앱의 요청(RPC)만, worker는 선택한 백그라운드 작업만, all은 둘 다 처리해요. 동시에 받을 수 있는 RPC 수는 각 서비스가 따로 제한해요. pool의 메모리 한도는 작업이 신고한 사용량에 적용되므로 RPC와 클라이언트에 필요한 메모리는 별도로 확보해요."
      ],
      "zh-Hans": [
        "三项服务如何共享计算资源？",
        "当 Searchlight、Flashlight 和 Whistle 在同一个 Carabiner 进程中运行时，它们共享 CPU 和内存。一个 Camp worker pool 统一限制后台任务可以同时占用的 Worker 槽位数。",
        "同时运行 Searchlight 的索引维护任务和 Whistle 的消息投递任务。设置 CARABINER_POOL_WORKERS=8 后，整个进程共有 8 个 Worker 槽位。如果两类任务合计占用 6 个，就还剩 2 个。",
        "通过 CARABINER_MODE 选择进程的职责。serve 只处理应用请求（RPC），worker 只运行选定的后台任务，all 同时承担两项工作。各服务分别限制并发 RPC 数量。pool 的内存上限只计算任务声明的用量，需要另行为 RPC 和客户端预留内存。"
      ],
      "zh-Hant": [
        "三項服務如何共用運算資源？",
        "當 Searchlight、Flashlight 和 Whistle 在同一個 Carabiner 處理程序中執行時，三者共用 CPU 和記憶體。一個 Camp worker pool 統一限制背景工作能同時占用的 Worker 名額。",
        "同時執行 Searchlight 的索引維護工作與 Whistle 的訊息傳送工作。設定 CARABINER_POOL_WORKERS=8 後，整個處理程序共有 8 個 Worker 名額。兩類工作若合計占用 6 個，就還剩 2 個。",
        "透過 CARABINER_MODE 選擇處理程序的角色。serve 只處理應用程式的請求（RPC），worker 只執行指定的背景工作，all 則兩者兼顧。各服務分別限制同時處理的 RPC 數量。pool 的記憶體上限只計入工作宣告的用量，需另外為 RPC 和用戶端預留記憶體。"
      ]
    },
    diagram: {
      ja: ["実行枠はプロセス全体で8つです。2つの処理で合わせて6枠を使うと、残りは2枠です。", "インデックス保守", "メッセージ配信", "使用中", "空き"],
      en: ["With six slots in use across both tasks, two remain free in this process.", "Index maintenance", "Message delivery", "In use", "Free"],
      es: ["Si las dos tareas ocupan seis plazas en total, quedan dos libres en este proceso.", "Mantenimiento del índice", "Entrega de mensajes", "En uso", "Libres"],
      ko: ["두 작업이 합쳐서 슬롯 6개를 쓰면 이 프로세스에는 2개가 남아요.", "인덱스 관리", "메시지 전달", "사용 중", "남은 슬롯"],
      "zh-Hans": ["两类任务合计占用 6 个槽位，这个进程还剩 2 个可用。", "索引维护", "消息投递", "已占用", "可用"],
      "zh-Hant": ["兩類工作合計占用 6 個名額，這個處理程序還剩 2 個可用。", "索引維護", "訊息傳送", "已占用", "可用"]
    }
  },
  {
    id: "keyspaces", layer: 5, term: "Namespace · Keyspace",
    source: "https://github.com/anaregdesign/carabiner/blob/main/docs/namespace.md",
    copy: {
      ja: [
        "ディスクを共有してもデータが混ざらないのはなぜ？",
        "3つのサービスは同じ Hitch クラスターのディスク容量を分け合えます。アプリはリクエストごとにデータのまとまりを表す Namespace を指定します。各サービスは自分の名前と Namespace を組み合わせて、Hitch 上の保存先（Keyspace）を決めます。",
        "例えば、3つのサービスで shop という Namespace を使います。全文検索のインデックスは searchlight.shop、ドキュメントは flashlight.shop、メッセージと配信状況は whistle.shop に保存されます。",
        "同じクラスターでサービス名と Namespace がどちらも同じなら、呼び出し元が違っても保存先は同じです。Flint が利用者を認証し、アプリがその利用者に許可する操作と Namespace を決めます。Carabiner への接続では mTLS で呼び出し元のサービスを確認し、各サービスが操作の権限をチェックします。"
      ],
      en: [
        "How do services keep data separate on shared disks?",
        "All three services can share disk capacity in one Hitch cluster. Each request names a group of data called a Namespace. Each service combines its own name with that Namespace to identify a storage area in Hitch called a Keyspace.",
        "Use the Namespace shop across all three services. Full-text indexes go in searchlight.shop, documents in flashlight.shop, and messages and delivery progress in whistle.shop.",
        "On the same cluster, two callers choosing the same service and Namespace reach the same storage. Flint authenticates the user. The app decides which actions and Namespaces the user may access. Carabiner verifies the calling service through mTLS, and each service checks its permissions for the requested operation."
      ],
      es: [
        "¿Cómo se separan los datos al compartir discos?",
        "Los tres servicios pueden compartir el espacio en disco de un mismo clúster de Hitch. Cada solicitud indica un conjunto de datos llamado Namespace. Cada servicio combina su propio nombre con el Namespace para identificar un espacio de almacenamiento en Hitch llamado Keyspace.",
        "Usa el Namespace shop en los tres servicios. Los índices de texto completo se guardan en searchlight.shop, los documentos en flashlight.shop y los mensajes con el estado de sus entregas en whistle.shop.",
        "En un mismo clúster, dos clientes que eligen el mismo servicio y Namespace acceden al mismo espacio. Flint autentica al usuario. La aplicación decide qué operaciones y qué Namespaces puede usar. Carabiner verifica mediante mTLS la identidad del servicio que realiza la llamada y cada servicio comprueba sus permisos para la operación solicitada."
      ],
      ko: [
        "디스크를 공유해도 데이터가 섞이지 않는 이유는 뭘까요?",
        "세 서비스는 같은 Hitch 클러스터의 디스크 공간을 공유할 수 있어요. 앱은 요청마다 데이터 묶음을 가리키는 Namespace를 지정해요. 각 서비스는 자신의 이름과 Namespace를 조합해 Hitch의 저장 공간인 Keyspace를 정해요.",
        "세 서비스에서 모두 shop이라는 Namespace를 사용해 볼게요. 전문 검색 인덱스는 searchlight.shop에, 문서는 flashlight.shop에, 메시지와 전달 진행 상황은 whistle.shop에 저장돼요.",
        "같은 클러스터에서 서비스와 Namespace가 같으면 호출하는 쪽이 달라도 저장 공간은 같아요. Flint가 사용자의 신원을 확인하고 앱이 사용자에게 허용할 작업과 Namespace를 결정해요. Carabiner는 mTLS로 호출한 서비스의 신원을 확인하고 각 서비스는 요청한 작업에 필요한 권한을 확인해요."
      ],
      "zh-Hans": [
        "共用磁盘时，如何把各项服务的数据分开？",
        "三项服务可以共享同一个 Hitch 集群的磁盘容量。应用在每次请求中指定一组数据的名称，称为 Namespace。各项服务将自己的名称与 Namespace 组合起来，确定在 Hitch 中的存储空间，称为 Keyspace。",
        "假设三项服务都使用名为 shop 的 Namespace。全文索引存入 searchlight.shop，文档存入 flashlight.shop，消息和投递进度存入 whistle.shop。",
        "在同一个集群中，只要服务和 Namespace 相同，不同的调用方就会访问同一个存储空间。Flint 验证用户身份，应用决定用户可以执行哪些操作、访问哪些 Namespace。Carabiner 通过 mTLS 验证调用方的服务身份，各项服务再检查调用方是否有权执行请求的操作。"
      ],
      "zh-Hant": [
        "共用磁碟時，如何區隔各項服務的資料？",
        "三項服務可以共用同一個 Hitch 叢集的磁碟容量。應用程式在每次請求中指定一組資料的名稱，稱為 Namespace。各項服務將自己的名稱與 Namespace 組合起來，決定在 Hitch 中的儲存空間，稱為 Keyspace。",
        "假設三項服務都使用名為 shop 的 Namespace。全文索引存入 searchlight.shop，文件存入 flashlight.shop，訊息和傳送進度存入 whistle.shop。",
        "在同一個叢集中，只要服務和 Namespace 相同，不同的呼叫端就會存取同一個儲存空間。Flint 驗證使用者身分，應用程式決定使用者可以執行哪些操作、存取哪些 Namespace。Carabiner 透過 mTLS 驗證呼叫端的服務身分，各項服務再檢查呼叫端是否有權執行請求的操作。"
      ]
    },
    diagram: {
      ja: ["同じ shop を指定しても、サービス名が違えば別の Keyspace に保存されます。", "検索インデックス", "ドキュメント", "メッセージと配信状況", "共通の Hitch クラスタ"],
      en: ["All three services use shop. Each service name identifies a separate Keyspace.", "Search indexes", "Documents", "Messages and delivery status", "Shared Hitch cluster"],
      es: ["Los tres servicios usan shop. El nombre de cada servicio distingue su Keyspace.", "Índices de búsqueda", "Documentos", "Mensajes y estado de entrega", "Clúster de Hitch compartido"],
      ko: ["세 서비스 모두 shop을 쓰지만 서비스 이름에 따라 Keyspace가 세 개로 나뉘어요.", "검색 인덱스", "문서", "메시지와 전달 상태", "공유 Hitch 클러스터"],
      "zh-Hans": ["三项服务都指定 shop，服务名不同，数据就分别存入三个 Keyspace。", "搜索索引", "文档", "消息和投递进度", "共享的 Hitch 集群"],
      "zh-Hant": ["三項服務都指定 shop，服務名稱不同，資料就分別存入三個 Keyspace。", "搜尋索引", "文件", "訊息和傳送進度", "共用的 Hitch 叢集"]
    }
  }
);
