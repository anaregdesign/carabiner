// Each project has a short role, a plain-language introduction and a technical boundary.
const guideCopy = {
  ja: {
    docs:"ドキュメント", home:"概要", projects:"プロジェクト", learn:"技術解説", labs:"実験室",
    search:"検索", prompt:"プロジェクトや技術を検索", empty:"該当する項目がありません。別の言葉で検索してください。", close:"閉じる",
    headline:["アプリケーションに","必要な機能を、","ひとつの基盤で"],
    lead:"Carabiner の各 Replica で、全文検索、ドキュメント DB、Job Queue が CPU とメモリを共有します。保存先は共通の Hitch クラスタです。利用者の認証を担う Flint も、アプリと同じく Carabiner を使います。",
    diagram:["アプリ","認証","全文検索","ドキュメント DB","Job Queue","CPU・メモリを共有","ディスクを共有"],
    storage:["分散ストレージ","3台へのデータ複製を試す","Tarp のファイル管理"],
    scaling:{
      title:"コンピュートとストレージを<wbr>独立して水平スケール", lab:"負荷分散と再配置を見る",
      compute:["リクエストが増えたら","Carabiner を追加"], storage:["データが増えたら","Hitch Store を追加"],
      less:"台数を減らす", more:"台数を増やす", copies:"同じデータを3台に保存"
    },
    start:"仕組みを見る", explore:"技術から探す", roles:"プロジェクトと役割", map:"何を共有し、何を分ける？",
    routes:[
      ["コンピュート","3つの機能は、同じアドレスでリクエストを受け付けます。バックグラウンド処理を有効にすると、各機能が必要なときに共通の Worker Pool を使います。リクエストの同時実行数は機能ごとに管理します。",["検索索引の整理","集計結果の更新","メッセージの再配信"]],
      ["ディスク","検索索引、ドキュメント、配信の進捗は、同じ Hitch クラスタのディスクに保存します。図のアプリは3つの機能に同じ Namespace（demo）を指定しています。各機能は自分の名前を付けた別々の保存領域（Keyspace）を使います。",["検索索引","ドキュメント","メッセージと配信状況"]],
      ["認証","Flint がログインした利用者を確認し、アプリがその人に許可する操作を決めます。アプリが Carabiner に接続するときは、サービスの身元を mTLS で確認します。Flint 自身もアカウントの保存に Flashlight、処理の通知に Whistle を使います。",["利用者の認証","操作の認可","サービスの認証"]]
    ],
    see:"詳しく読む",
    all:"すべて", lessons:"疑問から、使われている技術とその限界をたどれます。", labIntro:"Flashlight、Hitch、Tarp を使った保存と復旧の仕組みをブラウザで試せます。",
    focus:"技術のポイント", example:"具体例", next:"次の解説", related:"関連プロジェクト", source:"実装と仕様", contents:"この章の内容",
    groups:["保存経路とスケーリング","ドキュメントと検索","同時更新と変更通知","障害と復旧"],
    feed:"ここで扱うのは Flashlight が Hitch を使って届ける変更通知です。Whistle のメッセージ配信とは独立しています。",
    project:{
      carabiner:carabinerProject["ja"], searchlight:searchlightProject["ja"],
      flashlight:["ドキュメントデータベース","アプリのデータを保存し、条件に合う情報を探します。","関連する項目をひとまとめにしたデータをドキュメントと呼びます。Flashlight はドキュメントの登録や検索を受け付け、検索に使う索引も更新します。","アプリはリクエストごとに Namespace を指定します。Flashlight は Hitch SDK を使い、ドキュメントと同期インデックスの変更を1回のトランザクションにまとめます。保存先は Hitch なので、リクエストを受けるサーバーと保存するサーバーを別々に増やせます。"],
      flint:["認証サービス","本人を確認し、複数のアプリで共通のログインを提供します。","利用者はパスキーでログインできます。Flint はどのアカウントでログインしたかをアプリに伝えます。会員資格や編集権限は各アプリが管理します。","Flint は OpenID Connect に対応します。アカウントとセッションは Flashlight に保存します。確認メールなどの仕事も登録内容と一緒に記録し、Whistle から通知を受けた Worker が実行します。"],
      whistle:["Job Queue とメッセージ配信","仕事の依頼を Worker に届け、配信の進み具合を記録します。","同じ Subscription を使う Worker は、届いた仕事を分担します。Whistle が依頼を配信し、実際の仕事は受け取った Worker が実行します。","送信先を Topic、配信を受ける単位を Subscription と呼びます。Pull では受信側が取りに来て、Push では Whistle が届けます。配信の進捗は Hitch に保存され、完了の応答が届かなければ再配信されることがあります。"],
      hitch:["分散キーバリューストア","データを複数のサーバーに分けて置き、コピーを保ちます。","Hitch はデータごとに目印となるキーを付けて扱います。キーに応じて保存先を決め、同じデータを複数のサーバーに持たせることで故障に備えます。","キーの範囲を shard、保存を担うサーバーを Store と呼びます。各 shard で Raft を使って変更の順序に合意します。3台で複製する場合、変更の確定には少なくとも2台の合意が必要です。"],
      tarp:["組み込みストレージエンジン","サーバー内のファイルにデータを書き込み、読み出します。","Tarp は各 Hitch Store の中で動くライブラリです。新しいデータを書き足し、どのファイルのどこに記録したかを索引に残します。","B+tree の索引をたどると、キーからファイル内の位置がわかります。古い記録が増えたら、必要なものを新しいファイルへ移す compaction で領域を回収します。複数の Store 間での複製は Hitch が担います。"]
    }
  },
  en: {
    docs:"Documentation", home:"Overview", projects:"Projects", learn:"Guides", labs:"Labs",
    search:"Search", prompt:"Search projects and concepts", empty:"No results. Try another term.", close:"Close",
    headline:["One platform for","the services your","application needs"],
    lead:"Full-text search, a document database and a job queue share CPU and memory on each Carabiner replica. All replicas use the same Hitch cluster. Both the app and Flint, the sign-in service, use Carabiner.",
    diagram:["App","Sign-in","Full-text search","Document DB","Job queue","Shared CPU and memory","Shared disk space"],
    storage:["Distributed storage","Explore three replicas","How Tarp stores files"],
    scaling:{
      title:"Scale compute and storage independently", lab:"Explore scaling",
      compute:["More requests","Add Carabiner replicas"], storage:["More data","Add Hitch Stores"],
      less:"Remove one", more:"Add one", copies:"Three copies per data range"
    },
    start:"Explore the design", explore:"Browse guides", roles:"Explore the projects", map:"What do the services share?",
    routes:[
      ["Compute","All three services accept requests at one address. When background work is enabled, each service draws on a common worker pool as needed. Each service controls its own concurrent RPCs.",["Index maintenance","Projection updates","Message retries"]],
      ["Disk","Search indexes, documents and delivery progress use disk space on the same Hitch cluster. Here the app selects the same Namespace (demo) for all three services. Each service adds its own name to form a separate storage area called a Keyspace.",["Search indexes","Documents","Messages and delivery status"]],
      ["Authentication","Flint verifies who signed in. The app decides what that person can do. When the app connects to Carabiner, mTLS verifies the calling service. Flint itself uses Flashlight for accounts and Whistle to signal pending work.",["Verify user","Authorize action","Verify service"]]
    ],
    see:"Read more",
    all:"All", lessons:"Start with a question. Learn how each mechanism works and where its limits are.", labIntro:"Experiment in your browser with storage and recovery in Flashlight, Hitch and Tarp.",
    focus:"How it works", example:"Example", next:"Next guide", related:"Related projects", source:"Implementation and specification", contents:"In this lab",
    groups:["Storage paths and scaling","Documents and queries","Concurrent writes and change feeds","Failures and recovery"],
    feed:"This is Flashlight’s change feed, delivered through Hitch. It operates independently of Whistle messaging.",
    project:{
      carabiner:carabinerProject["en"], searchlight:searchlightProject["en"],
      flashlight:["Document database","Store app data and find records that match a set of conditions.","A document groups related fields into one record. Flashlight accepts writes and searches, keeping indexes up to date so apps can find matching documents.","Each request specifies a Namespace. Flashlight uses the Hitch SDK to commit document and synchronous index changes in a single transaction. With the data held in Hitch, you can scale request handling and storage independently."],
      flint:["Identity provider","Verify who signs in and share sign-in across apps.","People can sign in with a passkey. Flint tells the app which account signed in. Each app manages its own membership and editing privileges.","Flint speaks OpenID Connect and stores accounts and sessions in Flashlight. It records pending work such as confirmation emails alongside registration data. A Worker acts on that record when Whistle signals it."],
      whistle:["Job queue and messaging","Deliver work to workers and track delivery progress.","Workers on the same Subscription share the work. Whistle delivers the message and the receiving worker runs the job.","Publishers send to a Topic. Each Subscription gets its own copy. A consumer can request work with Pull or receive it from Whistle via Push. Whistle stores progress in Hitch and may deliver a message again if confirmation is missing."],
      hitch:["Distributed key-value store","Spread data across servers and keep copies in sync.","Hitch uses a key to identify each value and decide where it belongs. Keeping copies on multiple storage servers helps the system withstand failures.","Each range of keys is a shard. The servers, called Stores, use Raft to agree on the order of changes for each shard. With three replicas, at least two must agree to commit a change."],
      tarp:["Embedded storage engine","Write data to files and locate it again on disk.","Tarp is a library inside each Hitch Store. It appends new records and keeps an index of where each one lives.","A B+tree index maps a key to a position in a file. As old records accumulate, compaction moves the records still needed into new files to reclaim space. Hitch handles replication between Stores."]
    }
  }
};
