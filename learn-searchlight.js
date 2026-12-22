const searchlightProject = {
  ja: [
    "全文検索",
    "本文やタイトルから検索語を探し、関連度の高い順に文書を返します。",
    "Flashlight に原文を保存する場合、アプリは検索対象にする部分を選んで Searchlight に送ります。キーワードを入力すると、複数の言語が混ざった文書も検索できます。",
    "Carabiner 上で動く Searchlight は、検索用のテキストとインデックスを Hitch に保存します。アプリは Namespace とインデックス名を指定して Search を呼び出し、文書の ID、バージョン、スコアを受け取ります。利用者ごとの閲覧権限はアプリが確認します。"
  ],
  en: [
    "Full-text search",
    "Find words in titles and body text and rank matching documents by relevance.",
    "If you store original documents in Flashlight, your app selects the text to send to Searchlight. A single query can find words in several languages within the same document.",
    "Searchlight runs in Carabiner and stores the selected text and its index in Hitch. The app calls Search with a Namespace and an index name and gets document IDs, versions and scores. The app decides what each user may see."
  ],
  es: [
    "Búsqueda de texto completo",
    "Busca palabras en el título y el cuerpo de los documentos y ordena los resultados por relevancia.",
    "Si guardas los originales en Flashlight, tu app elige qué texto enviar a Searchlight. Una sola consulta permite buscar palabras en varios idiomas dentro del mismo documento.",
    "Carabiner ejecuta la búsqueda. Searchlight guarda el texto seleccionado y su índice en Hitch. La app indica el Namespace y el nombre del índice al llamar a Search y recibe los identificadores, las versiones y las puntuaciones de los documentos. La app decide qué puede ver cada usuario."
  ],
  ko: [
    "전문 검색",
    "제목과 본문에서 검색어를 찾고 관련성이 높은 문서부터 보여 줘요.",
    "원문을 Flashlight에 저장한다면 앱이 검색에 쓸 부분을 골라 Searchlight에 보내요. 한 문서에 여러 언어가 섞여 있어도 한 번에 검색할 수 있어요.",
    "Carabiner에서 실행되는 Searchlight는 선택한 텍스트와 인덱스를 Hitch에 저장해요. 앱은 Namespace와 인덱스 이름을 지정해 Search를 호출하고 문서 ID, 버전, 점수를 받아요. 사용자에게 어떤 내용을 보여 줄지는 앱이 결정해요."
  ],
  "zh-Hans": [
    "全文搜索",
    "在标题和正文中查找关键词，按相关性从高到低排列文档。",
    "如果原文保存在 Flashlight 中，应用会选出需要搜索的内容并发送给 Searchlight。一次查询就能在同一篇文档中查找不同语言的词语。",
    "Carabiner 执行搜索，Searchlight 将选定的文本和索引存入 Hitch。应用调用 Search 时指定 Namespace 和索引名称，得到文档 ID、版本和得分。每位用户能看到哪些内容由应用决定。"
  ],
  "zh-Hant": [
    "全文搜尋",
    "在標題與內文中尋找關鍵字，依相關性由高到低排列文件。",
    "如果原文儲存在 Flashlight，應用程式會選出要搜尋的文字並傳給 Searchlight。即使同一份文件混用多種語言，也能一次搜尋不同語言的詞彙。",
    "Carabiner 執行搜尋，Searchlight 將選取的文字和索引儲存在 Hitch。應用程式呼叫 Search 時指定 Namespace 和索引名稱，取得文件 ID、版本及分數。每位使用者能看哪些內容由應用程式決定。"
  ]
};

window.lessons.push(
  {
    id: "full-text", layer: 6, term: "Inverted index · BM25",
    source: "https://github.com/anaregdesign/searchlight/blob/main/docs/specification.md#sl-08--matching",
    copy: {
      ja: [
        "検索語がタイトルと本文に分かれていても見つかる？",
        "Searchlight は、語から文書とその語の出現位置を引ける索引（Inverted index）を作ります。検索時には、必要な語が文書のどこにあればよいかを指定できます。",
        "タイトルが「東京駅」、本文が「GO」の文書を「東京駅 Go」で検索します。英字の大文字と小文字は区別しません。既定の ALL では両方の語が文書内にあれば一致します。PHRASE では同じ欄に順番どおり続けて現れる必要があります。",
        "「東京駅」を探すときは、「東京」と「京駅」が一文字ずつずれた位置にあるかを確認します。一致した文書には、語の珍しさ、出現回数、文書の長さをもとに BM25 で点数を付け、高い順に返します。"
      ],
      en: [
        "Can a search match words split between the title and body?",
        "Searchlight builds an inverted index that maps each term to the documents and positions where it occurs. You can choose how close together the search terms need to be.",
        "Search for “東京駅 Go” in a document with the title “東京駅” and body “GO”. Capitalization makes no difference. The default ALL mode finds both terms anywhere in the document. PHRASE requires them to appear consecutively in order in the same field.",
        "To match 東京駅, Searchlight checks that the pairs 東京 and 京駅 start one position apart in that order. It then ranks matching documents by BM25 score using each term’s rarity, its frequency in the document and the document’s length."
      ],
      es: [
        "¿Puede una búsqueda encontrar palabras repartidas entre el título y el cuerpo?",
        "Searchlight crea un índice invertido que indica en qué documentos y posiciones aparece cada término. Al buscar, puedes elegir si los términos deben aparecer juntos.",
        "Busca «東京駅 Go» en un documento con el título «東京駅» y el cuerpo «GO». Las mayúsculas no afectan al resultado. El modo predeterminado ALL admite ambos términos en cualquier parte del documento. PHRASE exige que aparezcan seguidos, en ese orden y en el mismo campo.",
        "Para encontrar 東京駅, Searchlight comprueba que el par 京駅 empiece una posición después de 東京. Ordena los documentos por su puntuación BM25, que tiene en cuenta la rareza de cada término, su frecuencia en el documento y la longitud del documento."
      ],
      ko: [
        "검색어가 제목과 본문에 나뉘어 있어도 찾을 수 있나요?",
        "Searchlight는 각 검색어가 어느 문서의 어느 위치에 나오는지 기록한 역색인을 만들어요. 검색할 때는 단어들이 서로 붙어 있어야 하는지 선택할 수 있어요.",
        "제목이 ‘東京駅’이고 본문이 ‘GO’인 문서에서 ‘東京駅 Go’를 검색해 봐요. 영문 대소문자는 구분하지 않아요. 기본 모드인 ALL은 문서 어디에든 두 검색어가 모두 있으면 돼요. PHRASE는 같은 필드에 두 검색어가 순서대로 연달아 나와야 해요.",
        "東京駅을 찾을 때는 東京이 시작하는 위치 바로 다음에 京駅이 시작하는지 확인해요. 일치하는 문서는 각 검색어가 전체 문서에서 얼마나 드문지, 해당 문서에 몇 번 나오는지, 문서가 얼마나 긴지를 반영한 BM25 점수가 높은 순으로 정렬해요."
      ],
      "zh-Hans": [
        "搜索词分布在标题和正文中，也能搜到吗？",
        "Searchlight 建立倒排索引，记录每个词出现在哪些文档的哪些位置。搜索时可以选择是否要求这些词紧挨着出现。",
        "用「東京駅 Go」搜索标题为「東京駅」、正文为「GO」的文档。搜索不区分英文字母的大小写。默认模式 ALL 只要求两个词都出现在文档中。PHRASE 要求它们在同一字段中按顺序连续出现。",
        "搜索「東京駅」时，Searchlight 会检查「京駅」的起始位置是否紧跟在「東京」的起始位置之后。它根据每个词的稀有程度、在文档中的出现次数和文档长度计算 BM25 得分，再按得分从高到低排列匹配的文档。"
      ],
      "zh-Hant": [
        "搜尋詞分散在標題與內文中，也找得到嗎？",
        "Searchlight 建立倒排索引，記錄每個詞出現在哪些文件的哪些位置。搜尋時可以選擇是否要求這些詞緊接著出現。",
        "用「東京駅 Go」搜尋標題為「東京駅」、內文為「GO」的文件。搜尋不區分英文字母的大小寫。預設模式 ALL 只要求兩個詞都出現在文件中。PHRASE 要求它們在同一欄位依序連續出現。",
        "搜尋「東京駅」時，Searchlight 會檢查「京駅」的起始位置是否緊接在「東京」的起始位置之後。它依據每個詞的稀有程度、在文件中的出現次數與文件長度計算 BM25 分數，再按分數由高到低排列符合條件的文件。"
      ]
    },
    diagram: {
      ja: ["2語は別々の欄にあるため、ALL では一致し、PHRASE では一致しません。", "タイトル", "本文", "いずれかの語", "両方の語", "同じ欄で順に連続", "一致", "不一致"],
      en: ["The terms are in different fields, so ALL matches and PHRASE does not.", "Title", "Body", "Either term", "Both terms", "Consecutive in one field", "Match", "No match"],
      es: ["Los términos están en campos distintos. Coinciden con ALL, pero no con PHRASE.", "Título", "Cuerpo", "Al menos uno", "Ambos términos", "Seguidos en el mismo campo", "Coincide", "No coincide"],
      ko: ["두 단어가 서로 다른 필드에 있어 ALL에는 일치하지만 PHRASE에는 일치하지 않아요.", "제목", "본문", "한 단어 이상", "두 단어 모두", "한 필드에 순서대로 연속", "일치", "불일치"],
      "zh-Hans": ["两个词在不同字段中，符合 ALL 的条件，但不符合 PHRASE 的条件。", "标题", "正文", "至少一个词", "两个词", "在同一字段中依次连续出现", "匹配", "不匹配"],
      "zh-Hant": ["兩個詞分別在不同欄位，符合 ALL 的條件，但不符合 PHRASE 的條件。", "標題", "內文", "至少一個詞", "兩個詞", "在同一欄位依序連續出現", "符合", "不符合"]
    }
  },
  {
    id: "search-sync", layer: 6, term: "Write · Version",
    source: "https://github.com/anaregdesign/searchlight/blob/main/docs/specification.md#sl-01--who-owns-each-decision",
    copy: {
      ja: [
        "Flashlight の更新はいつ全文検索に反映される？",
        "同じ Carabiner で動いていても、Flashlight への保存だけでは検索用のコピーは変わりません。アプリが Searchlight に変更を送り、Write が成功すると、その後の検索に反映されます。",
        "アプリが記事の削除にバージョン 9 を付け、Flashlight から記事を削除します。Searchlight に削除が届くまで、検索結果にはバージョン 8 が残ることがあります。アプリは表示前に原文と閲覧権限を確かめ、削除済みの記事を除きます。",
        "アプリは同じ文書 ID の変更に、削除や再作成も含めて、前回より大きなバージョン番号を付けます。Searchlight は削除後も番号を保持するので、古い更新が遅れて届いても、削除した記事が検索結果に戻るのを防げます。"
      ],
      en: [
        "When does a Flashlight update reach full-text search?",
        "Even on the same Carabiner host, saving a document in Flashlight leaves the search copy unchanged. The app sends the change to Searchlight. Once Write succeeds, new searches reflect it.",
        "The app assigns version 9 to an article deletion and removes the article from Flashlight. Searchlight may still return version 8 until it receives the deletion. The app checks the source and the user’s access before displaying results and omits the deleted article.",
        "The app increases the version for every change to a document ID, including deletion and recreation. Searchlight remembers the version after deletion so a delayed older update cannot bring the article back into search results."
      ],
      es: [
        "¿Cuándo aparece un cambio de Flashlight en la búsqueda de texto completo?",
        "Aunque ambos servicios se ejecuten en el mismo Carabiner, guardar un documento en Flashlight no actualiza la copia de búsqueda. La app envía el cambio a Searchlight. Cuando Write termina con éxito, las nuevas búsquedas reflejan el cambio.",
        "La app asigna la versión 9 a la eliminación de un artículo y lo borra de Flashlight. Hasta que Searchlight reciba la eliminación, puede seguir devolviendo la versión 8. Antes de mostrar los resultados, la app comprueba el original y los permisos del usuario y omite el artículo eliminado.",
        "Para cada identificador de documento, la app aumenta la versión con cada cambio, incluso al borrar y volver a crear el documento. Searchlight conserva la versión tras el borrado. Así, una actualización anterior que llegue tarde no hará que el artículo reaparezca en los resultados."
      ],
      ko: [
        "Flashlight의 변경 사항은 언제 전문 검색에 반영되나요?",
        "같은 Carabiner에서 실행해도 Flashlight에 문서를 저장하는 것만으로는 검색용 사본이 바뀌지 않아요. 앱이 변경 사항을 Searchlight에 보내고 Write가 성공하면 이후 검색에 반영돼요.",
        "앱이 글을 삭제하는 작업에 버전 9를 부여하고 Flashlight에서 글을 지워요. 삭제 요청이 Searchlight에 도착할 때까지 검색 결과에 버전 8이 남아 있을 수 있어요. 앱은 결과를 보여 주기 전에 원문과 사용자의 열람 권한을 확인하고 삭제된 글을 제외해요.",
        "앱은 같은 문서 ID로 문서를 변경할 때마다 버전을 높여요. 삭제하거나 다시 만들 때도 마찬가지예요. Searchlight는 삭제 후에도 버전을 기억하므로 이전 버전의 변경 사항이 뒤늦게 도착해도 글이 검색 결과에 다시 나타나지 않아요."
      ],
      "zh-Hans": [
        "Flashlight 的更新何时会反映在全文搜索中？",
        "即使两个服务在同一个 Carabiner 中运行，只把文档存入 Flashlight 也不会更新搜索副本。应用将变更发给 Searchlight，Write 成功后，新的搜索就会反映这次变更。",
        "应用将删除操作标记为版本 9，并从 Flashlight 中删除文章。在 Searchlight 收到删除请求之前，搜索结果中可能还有版本 8。应用在显示结果前检查原文和用户的阅读权限，排除已删除的文章。",
        "对于同一文档 ID，应用在每次变更时都提高版本号，包括删除和重新创建。Searchlight 在删除后仍保留版本号，因此即使旧版本的更新延迟到达，也无法让文章重新出现在搜索结果中。"
      ],
      "zh-Hant": [
        "Flashlight 的更新何時會反映在全文搜尋結果中？",
        "即使兩項服務在同一個 Carabiner 中執行，只將文件儲存到 Flashlight 也不會更新搜尋用的副本。應用程式將變更傳給 Searchlight，Write 成功後，新的搜尋結果就會反映這次變更。",
        "應用程式將刪除操作標記為版本 9，並從 Flashlight 刪除文章。在 Searchlight 收到刪除請求前，搜尋結果中可能還有版本 8。應用程式在顯示結果前檢查原文與使用者的閱讀權限，排除已刪除的文章。",
        "對於同一個文件 ID，應用程式在每次變更時都提高版本號，包括刪除與重新建立。Searchlight 在刪除後仍保留版本號，因此即使舊版本的更新延遲送達，也無法讓文章重新出現在搜尋結果中。"
      ]
    },
    diagram: {
      ja: ["Searchlight は削除後も v9 を保持します。遅れて届いた v8 で記事が復活することはありません。", "操作", "原文を削除", "検索用コピーを削除", "遅れた更新", "削除済み", "検索に残る", "拒否"],
      en: ["Searchlight keeps v9 after deletion, so a late v8 update cannot bring the article back.", "App action", "Delete original", "Delete search copy", "Late update arrives", "Deleted", "Still listed", "Rejected"],
      es: ["Searchlight conserva la versión 9 tras el borrado. Una actualización tardía con la versión 8 no recupera el artículo.", "Acción de la app", "Borrar el original", "Borrar la copia", "Llega un cambio anterior", "Eliminado", "Aún aparece", "Rechazado"],
      ko: ["Searchlight는 삭제한 뒤에도 v9를 기억해요. 늦게 도착한 v8로 글이 되살아나지 않아요.", "앱의 작업", "원문 삭제", "검색용 사본 삭제", "이전 변경 도착", "삭제됨", "검색에 남음", "거부"],
      "zh-Hans": ["Searchlight 删除文章后仍保留版本号 v9，迟到的 v8 更新无法恢复文章。", "应用操作", "删除原文", "删除搜索副本", "旧更新到达", "已删除", "仍可搜到", "拒绝"],
      "zh-Hant": ["Searchlight 刪除文章後仍保留版本號碼 v9，較晚送達的 v8 更新無法讓文章重新出現。", "應用程式操作", "刪除原文", "刪除搜尋副本", "舊更新送達", "已刪除", "仍可搜到", "拒絕"]
    }
  }
);
