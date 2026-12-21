guideCopy.es = {
  docs:"Documentación", home:"Resumen", projects:"Proyectos", learn:"Guías", labs:"Laboratorio",
  search:"Buscar", prompt:"Buscar proyectos y conceptos", empty:"Sin resultados. Prueba con otro término.", close:"Cerrar",
  headline:["Una plataforma","para los servicios","de tu aplicación"],
  lead:"Carabiner ejecuta la búsqueda de texto completo, la base de datos documental y la cola de tareas en un mismo proceso. Comparten CPU y memoria en Carabiner y el espacio en disco de varios servidores a través de Hitch. Flint autentica a los usuarios.",
  diagram:["App","Acceso","Texto completo","BD documental","Cola de tareas","CPU y memoria compartidas","Disco compartido"],
  storage:["Almacenamiento distribuido","Explorar tres réplicas","Archivos de Tarp"],
  scaling:{
    title:"Amplía el cómputo y el almacenamiento por separado", lab:"Ver escalado",
    compute:["Más solicitudes","Añade réplicas de Carabiner"], storage:["Más datos","Añade Stores de Hitch"],
    less:"Quitar una unidad", more:"Añadir una unidad", copies:"Tres copias de cada rango"
  },
  start:"Ver el diseño", explore:"Ver guías", roles:"Explora los proyectos", map:"¿Qué comparten los servicios?",
  routes:[
    ["Cómputo","Los tres servicios reciben solicitudes en la misma dirección. Cuando se activan las tareas en segundo plano, cada servicio recurre al grupo común de workers según lo necesita. Cada servicio limita sus propias llamadas RPC simultáneas.",["Mantener índices","Actualizar proyecciones","Reintentar entregas"]],
    ["Disco","Los índices de búsqueda, los documentos y el estado de las entregas ocupan espacio en disco en el mismo clúster de Hitch. Aquí la app elige el mismo Namespace (demo) para los tres servicios. Cada uno añade su nombre para formar un espacio de almacenamiento propio, llamado Keyspace.",["Índices de búsqueda","Documentos","Mensajes y entregas"]],
    ["Autenticación","Flint comprueba quién ha iniciado sesión. La app decide qué puede hacer esa persona. Cuando la app se conecta a Carabiner, mTLS verifica la identidad del servicio. El propio Flint usa Flashlight para guardar cuentas y Whistle para avisar de tareas pendientes.",["Verifica al usuario","Autoriza la acción","Verifica el servicio"]]
  ],
  see:"Leer más",
  all:"Todo", lessons:"Elige una pregunta para descubrir cómo funciona cada tecnología y cuáles son sus límites.", labIntro:"Explora en tu navegador cómo se guardan y recuperan los datos en Flashlight, Hitch y Tarp.",
  focus:"Cómo funciona", example:"Ejemplo", next:"Siguiente guía", related:"Proyectos relacionados", source:"Código y especificación", contents:"En este laboratorio",
  groups:["Almacenamiento y escalado","Documentos y consultas","Escrituras simultáneas y avisos de cambios","Fallos y recuperación"],
  feed:"Aquí ves cómo Flashlight notifica los cambios a través de Hitch. Estas notificaciones funcionan de forma independiente de la mensajería de Whistle.",
  project:{
    carabiner:carabinerProject["es"], searchlight:searchlightProject["es"],
    flashlight:["Base de datos documental","Guarda los datos de la app y busca los registros que cumplen ciertas condiciones.","Un documento reúne varios campos relacionados en un solo registro. Flashlight permite guardar y buscar documentos. Mantiene los índices al día para que las aplicaciones encuentren lo que buscan.","Cada solicitud indica un Namespace. Flashlight usa el SDK de Hitch para confirmar los cambios de los documentos y sus índices síncronos en una sola transacción. Como Hitch se ocupa del almacenamiento, puedes añadir servidores para atender más solicitudes o para guardar más datos de forma independiente."],
    flint:["Proveedor de identidad","Verifica la identidad de cada persona y permite compartir el inicio de sesión entre varias apps.","Puedes iniciar sesión con una llave de acceso. Flint indica a la app qué cuenta has usado. Cada app decide quiénes son sus miembros y quién puede editar el contenido.","Flint usa OpenID Connect y guarda las cuentas y sesiones en Flashlight. Junto con los datos de registro, guarda las tareas pendientes, como el envío del correo de confirmación. Al recibir una señal de Whistle, un Worker de Flint consulta ese registro y ejecuta la tarea."],
    whistle:["Cola de tareas y mensajería","Entrega tareas a los workers y registra el progreso de las entregas.","Los workers de una misma Subscription se reparten las tareas. Whistle entrega el mensaje y el worker que lo recibe ejecuta la tarea.","El emisor publica el mensaje en un Topic. Cada Subscription recibe su propia copia. Con Pull, el destinatario solicita el mensaje. Con Push, Whistle se lo envía. Whistle guarda el progreso en Hitch y puede repetir la entrega si no recibe la confirmación."],
    hitch:["Almacén clave-valor distribuido","Distribuye los datos entre varios servidores y mantiene las copias sincronizadas.","Hitch usa una clave para identificar cada valor y decidir dónde guardarlo. Mantener copias en varios servidores permite que el sistema tolere fallos.","Cada intervalo de claves se llama shard. Los servidores de almacenamiento, llamados Stores, usan Raft para acordar el orden de los cambios en cada shard. Con tres réplicas, al menos dos deben estar de acuerdo para confirmar un cambio."],
    tarp:["Motor de almacenamiento integrado","Escribe datos en archivos y los localiza en el disco.","Tarp es una biblioteca que se ejecuta dentro de cada Store de Hitch. Añade registros al final de los archivos y anota su ubicación en un índice.","Un índice de tipo B+tree permite localizar un registro en un archivo a partir de su clave. Cuando se acumulan registros antiguos, la compactación traslada los registros vigentes a archivos nuevos para recuperar espacio. Hitch se encarga de la replicación entre Stores."]
  }
};
