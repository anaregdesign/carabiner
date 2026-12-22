window.lessons.push(
{
  "id": "btree",
  "layer": 2,
  "term": "B+ tree",
  "source": "https://github.com/anaregdesign/tarp/blob/v0.26.1/docs/format.md#private-btree-files",
  "diagram": {
    "ja": ["葉の K2 が指すのは、ファイル F3 の先頭から 128 バイト先です。", "K2 を検索", "範囲", "葉のキー", "保存先"],
    "en": ["The leaf entry for K2 points 128 bytes into file F3.", "Find K2", "Ranges", "Leaves", "Address"],
    "es": ["La entrada de K2 en la hoja apunta a 128 bytes del inicio del archivo F3.", "Buscar K2", "Rangos", "Hojas", "Posición"],
    "ko": ["리프의 K2는 파일 F3의 시작점에서 128바이트 떨어진 위치를 가리켜요.", "K2 찾기", "키 범위", "리프", "저장 위치"],
    "zh-Hans": ["叶子页中的 K2 指向距文件 F3 开头 128 字节的位置。", "查找 K2", "键范围", "叶子页", "存储位置"],
    "zh-Hant": ["葉節點中的 K2 指向距離檔案 F3 開頭 128 位元組的位置。", "查找 K2", "鍵範圍", "葉節點", "儲存位置"]
  },
  "copy": {
    "ja": [
      "B+木はどうやってデータを探す？",
      "B+木はキーを順番に並べ、探す範囲を段階的に絞り込む索引です。Tarp は標準でこの索引を使うので、ファイルを先頭から読む必要がありません。",
      "K2 を探すには、K1〜K3 の範囲を示す枝をたどります。枝の先にあるページ（葉）で K2 を引くと、記録がファイル F3 の先頭から 128 バイト先にあるとわかります。",
      "Tarp の葉にはキーと保存先が並び、値は DATA ファイルにあります。隣り合うキーの値が別のファイルにあっても、キーだけを列挙する KeysRange は索引だけで処理できます。"
    ],
    "en": [
      "How does a B+ tree find a record?",
      "A B+ tree is an index that keeps keys in order and narrows a search one range at a time. Tarp uses it by default to locate records without scanning entire files.",
      "To find K2, follow the branch for K1–K3 to a page called a leaf. Look up K2 on that page. Its entry points 128 bytes into file F3.",
      "Tarp keeps keys and addresses in leaf pages. The values live in DATA files, so neighboring keys may point to different files. KeysRange can list keys from the index alone, without reading those values."
    ],
    "es": [
      "¿Cómo localiza un registro un árbol B+?",
      "Un árbol B+ es un índice que ordena las claves y acota la búsqueda por rangos. Tarp lo usa por defecto para localizar registros sin leer archivos enteros.",
      "Para buscar K2, sigue la rama K1–K3 hasta una página llamada hoja. Busca K2 en esa página. Su entrada apunta a una posición a 128 bytes del inicio de F3.",
      "Tarp guarda las claves y las direcciones en las hojas. Los valores están en archivos DATA, así que dos claves contiguas pueden apuntar a archivos distintos. KeysRange puede enumerar las claves usando solo el índice, sin leer los valores."
    ],
    "ko": [
      "B+ 트리는 어떻게 데이터를 찾을까요?",
      "B+ 트리는 키를 순서대로 정리하고 검색 범위를 단계별로 좁혀 가는 색인이에요. Tarp는 이 기본 색인으로 파일 전체를 읽지 않고도 기록을 찾아요.",
      "K2를 찾으려면 K1~K3 범위의 가지를 따라 리프라는 페이지에 도착해요. 이 페이지에서 K2를 찾으면 파일 F3의 시작점에서 128바이트 떨어진 위치에 기록이 있다고 나와요.",
      "Tarp는 리프 페이지에 키와 위치를 저장해요. 값은 DATA 파일에 있어서 이웃한 키가 서로 다른 파일을 가리킬 수 있어요. KeysRange는 값을 읽지 않고 색인만으로 키 목록을 보여 줘요."
    ],
    "zh-Hans": [
      "B+ 树怎样查找记录？",
      "B+ 树是一种按键排序、逐步缩小查找范围的索引。Tarp 默认用它定位记录，无需从头扫描整个文件。",
      "查找 K2 时，沿 K1 到 K3 的分支找到叶子页。页中 K2 对应的索引项指向文件 F3 开头往后 128 字节的位置。",
      "Tarp 在叶子页中保存键和地址。值存放在 DATA 文件中，相邻的键可能指向不同的文件。KeysRange 只读索引就能列出键，无需读取这些值。"
    ],
    "zh-Hant": [
      "B+ 樹怎麼查找紀錄？",
      "B+ 樹是一種依鍵排序、逐步縮小查找範圍的索引。Tarp 預設用它定位紀錄，無須從頭掃描整個檔案。",
      "查找 K2 時，沿著 K1 到 K3 的分支找到葉節點。頁面上 K2 對應的索引項目指向檔案 F3 開頭往後 128 位元組的位置。",
      "Tarp 在葉節點中儲存鍵和位址。值存放在 DATA 檔案中，相鄰的鍵可能指向不同的檔案。KeysRange 只要讀取索引就能列出鍵，無須讀取這些值。"
    ]
  }
},
{
  "id": "compaction",
  "layer": 2,
  "term": "Incremental compaction",
  "source": "https://github.com/anaregdesign/tarp/blob/v0.26.1/docs/durability.md#maintenance-capacity-and-backup",
  "diagram": {
    "ja": ["K2 の参照先を F2 に切り替え、F1 を使う処理がなくなってから F1 を削除します。", "旧版", "コピー", "削除を待つ", "K2 の新しい参照先"],
    "en": ["The index now points to K2 in F2, but Tarp waits until F1 is no longer in use to delete it.", "Obsolete", "Copy", "Awaiting deletion", "New index target for K2"],
    "es": ["El índice ya apunta a K2 en F2, pero Tarp espera a que nadie use F1 para borrarlo.", "Obsoleto", "Copiar", "Pendiente de borrado", "Nueva ubicación de K2 en el índice"],
    "ko": ["색인이 F2의 K2를 가리키게 한 뒤 F1을 쓰는 작업이 없어지면 F1을 삭제해요.", "이전 버전", "복사", "삭제 대기", "색인에 기록된 K2의 새 위치"],
    "zh-Hans": ["索引改为指向 F2 中的 K2，等到没有任务再使用 F1 时，Tarp 才会删除 F1。", "旧版本", "复制", "等待删除", "索引中 K2 的新位置"],
    "zh-Hant": ["索引改為指向 F2 中的 K2，等到沒有工作再使用 F1 時，Tarp 才會刪除 F1。", "舊版本", "複製", "等待刪除", "索引中 K2 的新位置"]
  },
  "copy": {
    "ja": [
      "増分コンパクションで空き容量を増やすには？",
      "Tarp は値を更新するたびに新しい記録を追記します。古い記録が占める容量を少しずつ取り戻す作業が増分コンパクションです。",
      "K1 の値を v1 から v2 に更新しました。追記を終えたファイル F1 には古い v1 と、まだ必要な K2 の記録があります。Tarp は K2 の記録を F2 に移し、索引の参照先を F2 に変更します。",
      "コピー中は新旧のファイルが両方必要です。索引を切り替えても、バックアップやスナップショットが F1 を使っている間は削除できません。空き容量が増えるのは F1 を削除したときです。"
    ],
    "en": [
      "How does incremental compaction reclaim space?",
      "Tarp appends a new record whenever a value changes. Incremental compaction recovers the space taken by obsolete records in small steps.",
      "K1 changes from v1 to v2. File F1 is closed to new writes and contains the old v1 and a current record for K2. Tarp moves K2’s record to F2 and updates the index to point there.",
      "Both files need space during the copy. After the index switches to F2, a backup or snapshot may still need F1. Tarp recovers the space only when it can delete F1."
    ],
    "es": [
      "¿Cómo recupera espacio la compactación incremental?",
      "Tarp añade un registro cuando cambia un valor. La compactación incremental recupera poco a poco el espacio que ocupan los registros obsoletos.",
      "El valor de K1 cambia de v1 a v2. F1 ya no recibe escrituras y contiene el antiguo v1 y el registro vigente de K2. Tarp traslada el registro de K2 a F2 y actualiza el índice para que apunte allí.",
      "Durante la copia se necesita espacio para ambos archivos. Aunque el índice ya apunte a F2, una copia de seguridad o una instantánea aún puede necesitar F1. Tarp recupera el espacio cuando puede borrar F1."
    ],
    "ko": [
      "증분 컴팩션은 어떻게 공간을 확보할까요?",
      "Tarp는 값이 바뀔 때마다 새 기록을 덧붙여요. 오래된 기록이 차지한 공간을 조금씩 회수하는 작업을 증분 컴팩션이라고 해요.",
      "K1의 값이 v1에서 v2로 바뀌었어요. 기록 추가가 끝난 파일 F1에는 옛 값 v1과 아직 필요한 K2의 기록이 있어요. Tarp는 K2의 기록을 F2로 옮기고 색인이 F2를 가리키게 해요.",
      "복사 중에는 두 파일을 모두 보관할 공간이 필요해요. 색인이 F2를 가리키더라도 백업이나 스냅샷이 F1을 쓰고 있다면 기다려야 해요. F1을 삭제해야 공간이 생겨요."
    ],
    "zh-Hans": [
      "增量合并如何回收空间？",
      "Tarp 在值变化时追加一条新记录。增量合并会分批回收过期记录占用的空间。",
      "K1 的值从 v1 变为 v2。已停止追加的文件 F1 中既有旧值 v1，也有仍然有效的 K2 记录。Tarp 把 K2 的记录移到 F2，再将索引指向新位置。",
      "复制期间，两个文件都要占用空间。即使索引已指向 F2，备份或快照仍可能需要 F1。等到可以删除 F1 时，Tarp 才能回收空间。"
    ],
    "zh-Hant": [
      "增量合併如何回收空間？",
      "Tarp 在值變動時加上一筆新紀錄。增量合併會分批回收過時紀錄占用的空間。",
      "K1 的值從 v1 變為 v2。已停止寫入的檔案 F1 裡有舊值 v1，也有仍然有效的 K2 紀錄。Tarp 把 K2 的紀錄移到 F2，再將索引指向新位置。",
      "複製期間，兩個檔案都會占用空間。即使索引已指向 F2，備份或快照仍可能需要 F1。等到可以刪除 F1 時，Tarp 才能回收空間。"
    ]
  }
},
{
  "id": "lru",
  "layer": 2,
  "term": "LRU",
  "source": "https://github.com/anaregdesign/tarp/blob/v0.26.1/README.md#contract",
  "diagram": {
    "ja": ["K1 をもう一度読んだため、K3 が入るときにキャッシュから外れるのは K2 です。", "読み取り", "外れる値", "キャッシュ", "前に使用", "直近に使用"],
    "en": ["Rereading K1 makes K2 the least recently used, so K2 leaves the cache when K3 arrives.", "Read", "Evicted", "Cache", "Least recent", "Most recent"],
    "es": ["Al volver a leer K1, K2 pasa a ser el menos reciente y sale de la caché al entrar K3.", "Lectura", "Sale", "Caché", "Menos reciente", "Más reciente"],
    "ko": ["K1을 다시 읽었기 때문에 K3이 들어올 때 캐시에서 빠지는 값은 K2예요.", "읽기", "제외", "캐시", "이전 사용", "최근 사용"],
    "zh-Hans": ["再次读取 K1 后，K2 成了最久没用过的值，因此 K3 进入缓存时会移出 K2。", "读取", "移出", "缓存", "较早使用", "最近使用"],
    "zh-Hant": ["再次讀取 K1 後，K2 成了最久沒用過的值，因此 K3 進入快取時會移出 K2。", "讀取", "移出", "快取", "較早使用", "最近使用"]
  },
  "copy": {
    "ja": [
      "LRU はどのデータをキャッシュから外す？",
      "Tarp は一度読んだ値をメモリに一時保存して、読み直しを減らします。このキャッシュが埋まると、最後に使ってから最も時間がたった値を外します。これが LRU（Least Recently Used）です。",
      "同じ大きさの値を 2 件だけキャッシュできるとします。K1、K2、K1 の順に読みました。次に K3 を読むと、直前に使った K1 が残り、K2 が外れます。",
      "Tarp はキーと値に管理情報を加えたバイト数で容量を計算します。大きな項目を入れるために、複数の項目を外すこともあります。K2 の値はディスクに残るので、次の Get で読み直せます。"
    ],
    "en": [
      "Which value does LRU evict from the cache?",
      "Tarp keeps recently read values in memory to avoid repeated disk reads. When this cache fills up, LRU (least recently used) removes the value that has gone unused the longest.",
      "Suppose two equal-sized values fit. Read K1, K2 and then K1 again. Reading K3 now evicts K2 because you used K1 more recently.",
      "Tarp counts the bytes used by keys, values and entry metadata. A large entry may displace several smaller ones. K2 stays on disk, so the next Get can read it again."
    ],
    "es": [
      "¿Qué valor retira LRU de la caché?",
      "Tarp conserva en memoria los valores leídos para evitar lecturas repetidas del disco. Cuando se llena esta caché, LRU (Least Recently Used) retira el valor que lleva más tiempo sin usarse.",
      "Imagina que caben dos valores del mismo tamaño. Lees K1, luego K2 y otra vez K1. Al leer K3 se retira K2 porque has usado K1 más recientemente.",
      "Tarp cuenta los bytes de las claves, los valores y los metadatos de cada entrada. Una entrada grande puede desplazar a varias pequeñas. K2 sigue en disco y la siguiente llamada a Get puede volver a leerlo."
    ],
    "ko": [
      "LRU는 캐시에서 어떤 값을 뺄까요?",
      "Tarp는 디스크를 반복해서 읽지 않도록 읽은 값을 메모리에 잠시 보관해요. 이 캐시가 가득 차면 마지막으로 사용한 지 가장 오래된 값을 빼요. 이 규칙이 LRU(Least Recently Used)예요.",
      "같은 크기의 값 두 개만 들어간다고 해 볼게요. K1, K2, K1 순서로 읽었어요. 이제 K3를 읽으면 방금 사용한 K1은 남고 K2는 빠져요.",
      "Tarp는 키와 값, 항목 관리 정보가 차지하는 바이트 수를 계산해요. 큰 항목을 넣으려면 작은 항목을 여러 개 뺄 수도 있어요. K2는 디스크에 남아 있어서 다음 Get으로 다시 읽을 수 있어요."
    ],
    "zh-Hans": [
      "LRU 会从缓存中移出哪个值？",
      "Tarp 把读过的值暂存在内存中，减少重复读盘。缓存满时，LRU（Least Recently Used）先移出最久没用过的值。",
      "假设缓存能放两个大小相同的值。依次读取 K1、K2、K1。接着读取 K3 时，刚用过的 K1 会留下，K2 会被移出。",
      "Tarp 按键、值和条目元数据占用的字节数计算容量。加入一个大条目可能要移出多个小条目。K2 仍在磁盘上，下次调用 Get 可以重新读取。"
    ],
    "zh-Hant": [
      "LRU 會從快取中移出哪個值？",
      "Tarp 把讀過的值暫存在記憶體裡，減少重複讀取磁碟。快取滿時，LRU（Least Recently Used）先移出最久沒用過的值。",
      "假設快取能放兩個大小相同的值。依序讀取 K1、K2、K1。接著讀取 K3 時，剛用過的 K1 會留下，K2 會被移出。",
      "Tarp 依鍵、值和項目中繼資料占用的位元組數計算容量。加入一個大項目可能得移出好幾個小項目。K2 仍在磁碟上，下次呼叫 Get 可以重新讀取。"
    ]
  }
}
);
