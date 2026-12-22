guideCopy['zh-Hans'] = {
  docs:"文档", home:"概览", projects:"项目", learn:"技术解读", labs:"实验室",
  search:"搜索", prompt:"搜索项目或技术概念", empty:"没有匹配的结果。请换个关键词试试。", close:"关闭",
  headline:["一个平台，","提供应用所需的功能"],
  lead:"全文搜索、文档数据库和任务队列在每个 Carabiner 实例中共享 CPU 和内存。所有实例都将数据存入同一 Hitch 集群。负责用户身份认证的 Flint 也和应用一样使用 Carabiner。",
  diagram:["应用","身份认证","全文搜索","文档数据库","任务队列","共享 CPU 和内存","共享磁盘空间"],
  storage:["分布式存储","查看数据如何在三个 Store 之间复制","管理每个 Store 的本地文件"],
  scaling:{
    title:"计算与存储可以独立水平扩展", lab:"查看负载均衡与数据分布",
    compute:["请求增多","增加 Carabiner 实例"], storage:["数据增多","增加 Hitch Store"],
    less:"减少一台", more:"增加一台", copies:"每份数据保存在三台 Store 上"
  },
  start:"了解架构", explore:"浏览技术解读", roles:"各项目的作用", map:"哪些资源共享，哪些彼此独立？",
  routes:[
    ["计算资源","三项功能通过同一个地址接收请求。启用后台任务后，各项功能按需使用同一个Worker Pool。每项功能单独限制并发 RPC 的数量。",["维护搜索索引","更新聚合结果","重试投递"]],
    ["磁盘","搜索索引、文档和投递进度都存放在同一个 Hitch 集群的磁盘上。图中的应用为三项功能指定了相同的 Namespace（demo）。每项功能加上自己的名称，形成单独的存储空间（Keyspace）。",["搜索索引","文档","消息和投递状态"]],
    ["身份认证","Flint 确认登录用户的身份，应用决定该用户可以执行哪些操作。应用连接 Carabiner 时，通过 mTLS 验证调用服务的身份。Flint 自身也用 Flashlight 存储账号，用 Whistle 发送任务通知。",["验证用户","授权操作","验证服务"]]
  ],
  see:"了解详情",
  all:"全部", lessons:"从一个个具体问题出发，了解每项技术的原理和局限。", labIntro:"在浏览器中体验 Flashlight、Hitch 和 Tarp 如何存储和恢复数据。",
  focus:"工作原理", example:"示例", next:"下一篇", related:"相关项目", source:"实现与规范", contents:"本次实验",
  groups:["存储路径与扩展","文档与查询","并发写入与变更通知","故障与恢复"],
  feed:"这里演示的是 Flashlight 通过 Hitch 发送的变更通知。它与 Whistle 的消息投递功能相互独立。",
  project:{
    carabiner:carabinerProject["zh-Hans"], searchlight:searchlightProject["zh-Hans"],
    flashlight:["文档数据库","保存应用数据，找出符合条件的记录。","一份文档把相关字段组织成一条记录。Flashlight 处理文档的写入和查询，并更新索引，方便应用查找所需的文档。","每次请求指定一个 Namespace。Flashlight 使用 Hitch SDK，在同一笔事务中提交文档和同步索引的变更。数据存放在 Hitch 中，因此处理请求和存储数据的服务器可以分别扩容。"],
    flint:["身份认证服务","验证用户身份，让多个应用共用一套登录服务。","用户可以用通行密钥登录。Flint 告诉应用登录的是哪个账号。各应用自行管理会员资格和编辑权限。","Flint 支持 OpenID Connect，将账号和会话保存在 Flashlight 中。Flint 保存注册信息时也会记下待办任务，例如发送确认邮件。Worker 收到 Whistle 的通知后，根据记录执行任务。"],
    whistle:["任务队列与消息投递","将任务投递给 Worker，跟踪投递进度。","同一 Subscription 下的 Worker 分担任务。Whistle 负责投递消息，收到消息的 Worker 负责执行任务。","发布方向 Topic 发送消息，每个 Subscription 各收到一份。接收方可以用 Pull 主动获取消息，也可以通过 Push 由 Whistle 投递。Whistle 将进度保存在 Hitch 中。如果没收到确认，可能会再次投递。"],
    hitch:["分布式键值存储","将数据分散到多台服务器上，保持各副本同步。","Hitch 用键标识每个值，并据此决定存储位置。将副本保存在多台服务器上，能降低单台服务器故障的影响。","每个键范围称为一个分片（shard）。存储服务器称为 Store。各 Store 通过 Raft 就每个分片内的变更顺序达成一致。如果三台服务器各持有一份副本，至少要有两台同意才能提交变更。"],
    tarp:["嵌入式存储引擎","把数据写入文件，需要时再从磁盘读取。","Tarp 是每个 Hitch Store 内部使用的程序库。它把新记录追加到文件末尾，用索引记下每条记录在哪个文件的什么位置。","通过 B+ 树索引，可以根据键找到记录在文件中的位置。旧记录积累后，Tarp 会把仍需保留的记录移到新文件中，回收空间。这个过程称为 compaction。不同 Store 之间的数据复制由 Hitch 负责。"]
  }
};

guideCopy['zh-Hant'] = {
  docs:"說明文件", home:"總覽", projects:"專案", learn:"技術解說", labs:"實驗室",
  search:"搜尋", prompt:"搜尋專案或技術概念", empty:"找不到符合的結果。請換個關鍵字試試。", close:"關閉",
  headline:["一個平台，","提供應用程式所需的功能"],
  lead:"全文搜尋、文件資料庫和工作佇列在每個 Carabiner 執行個體中共用 CPU 和記憶體。所有執行個體都將資料存入同一個 Hitch 叢集。負責使用者身分驗證的 Flint 也和應用程式一樣使用 Carabiner。",
  diagram:["應用程式","身分驗證","全文搜尋","文件資料庫","工作佇列","共用 CPU 和記憶體","共用磁碟空間"],
  storage:["分散式儲存","查看資料如何在三個 Store 之間複寫","管理每個 Store 的本機檔案"],
  scaling:{
    title:"運算與儲存可各自水平擴充", lab:"查看負載平衡與資料配置",
    compute:["請求增加","新增 Carabiner 執行個體"], storage:["資料增加","新增 Hitch Store"],
    less:"減少一台", more:"增加一台", copies:"每份資料儲存在三台 Store 上"
  },
  start:"了解架構", explore:"瀏覽技術解說", roles:"各專案的用途", map:"哪些資源共用，哪些彼此獨立？",
  routes:[
    ["運算資源","三項功能透過同一個位址接收請求。啟用背景工作後，各項功能按需使用同一個 Worker Pool。每項功能各自限制同時處理的 RPC 數量。",["維護搜尋索引","更新彙總結果","重試傳遞"]],
    ["磁碟","搜尋索引、文件和傳遞進度都存放在同一個 Hitch 叢集的磁碟上。圖中的應用程式為三項功能指定了相同的 Namespace（demo）。每項功能加上自己的名稱，形成獨立的儲存空間（Keyspace）。",["搜尋索引","文件","訊息和傳遞狀態"]],
    ["身分驗證","Flint 確認登入者的身分，應用程式決定該使用者可以執行哪些操作。應用程式連線到 Carabiner 時，透過 mTLS 驗證呼叫服務的身分。Flint 本身也使用 Flashlight 儲存帳號，透過 Whistle 傳送工作通知。",["驗證使用者","授權操作","驗證服務"]]
  ],
  see:"深入了解",
  all:"全部", lessons:"從具體問題出發，了解各項技術的運作原理與限制。", labIntro:"在瀏覽器中體驗 Flashlight、Hitch 和 Tarp 如何儲存和復原資料。",
  focus:"運作原理", example:"範例", next:"下一篇", related:"相關專案", source:"實作與規格", contents:"本次實驗",
  groups:["儲存路徑與擴充","文件與查詢","並行寫入與變更通知","故障與復原"],
  feed:"這裡示範的是 Flashlight 透過 Hitch 發送的變更通知。這項功能與 Whistle 的訊息傳遞功能各自獨立運作。",
  project:{
    carabiner:carabinerProject["zh-Hant"], searchlight:searchlightProject["zh-Hant"],
    flashlight:["文件資料庫","儲存應用程式的資料，找出符合條件的紀錄。","一份文件把相關欄位組成一筆紀錄。Flashlight 處理文件的寫入與查詢，並更新索引，方便應用程式找到所需的文件。","每次請求指定一個 Namespace。Flashlight 使用 Hitch SDK，在同一筆交易中提交文件和同步索引的變更。資料存放在 Hitch 中，因此處理請求與儲存資料的伺服器可以分別擴充。"],
    flint:["身分驗證服務","驗證使用者身分，讓多個應用程式共用一套登入服務。","使用者可以透過通行密鑰登入。Flint 告訴應用程式是哪個帳號登入。各應用程式自行管理會員資格和編輯權限。","Flint 支援 OpenID Connect，將帳號和工作階段儲存在 Flashlight 中。Flint 儲存註冊資料時也會記下待辦工作，例如寄送確認信。Worker 收到 Whistle 的通知後，依照紀錄執行工作。"],
    whistle:["工作佇列與訊息傳遞","將工作傳給 Worker，追蹤傳遞進度。","同一個 Subscription 的 Worker 分擔工作。Whistle 負責傳遞訊息，收到訊息的 Worker 負責執行工作。","發布端將訊息傳至 Topic，每個 Subscription 各收到一份。接收端可以用 Pull 主動取得訊息，也可以透過 Push 由 Whistle 傳送。Whistle 將進度儲存在 Hitch 中。如果沒收到確認，可能會再次傳送。"],
    hitch:["分散式鍵值儲存","將資料分散到多台伺服器上，讓各副本保持同步。","Hitch 用鍵識別每個值，並據此決定儲存位置。將副本保存在多台伺服器上，能降低單台伺服器故障的影響。","每個鍵範圍稱為一個分片（shard）。儲存伺服器稱為 Store。各 Store 透過 Raft 就每個分片內的變更順序達成共識。如果三台伺服器各持有一份副本，至少要有兩台同意才能提交變更。"],
    tarp:["嵌入式儲存引擎","把資料寫入檔案，需要時再從磁碟讀取。","Tarp 是每個 Hitch Store 內部使用的函式庫。它把新紀錄加到檔案末端，並用索引記下每筆紀錄在哪個檔案的哪個位置。","透過 B+ 樹索引，可以依鍵找到紀錄在檔案中的位置。舊紀錄累積後，Tarp 會將仍需保留的紀錄移到新檔案中，回收空間。這個過程稱為 compaction。不同 Store 之間的資料複寫由 Hitch 負責。"]
  }
};
