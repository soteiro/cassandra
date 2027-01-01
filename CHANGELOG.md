# Changelog

## [0.44.0](https://github.com/soteiro/cassandra/compare/v0.43.0...v0.44.0) (2027-01-01)


### Features

* **command-bar:** agregar guardado rápido de tareas y subtareas ([#508](https://github.com/soteiro/cassandra/issues/508)) ([3b45d2a](https://github.com/soteiro/cassandra/commit/3b45d2a9218262871991061f21c42c4644b0878a))
* **configuracion:** agregar buscador en vista de API keys ([#507](https://github.com/soteiro/cassandra/issues/507)) ([5837dc0](https://github.com/soteiro/cassandra/commit/5837dc002373a6f3332d529250d59f67ee67aa2e))
* **crm:** agregar tipos de relación ex_colega y personal con migración ([#510](https://github.com/soteiro/cassandra/issues/510)) ([bbff06c](https://github.com/soteiro/cassandra/commit/bbff06cee1202c5d410c3c8a165c91ac4516192e))
* **crm:** crear tabla empresas cifrada y selector de empresas conocidas ([#511](https://github.com/soteiro/cassandra/issues/511)) ([51d9fbe](https://github.com/soteiro/cassandra/commit/51d9fbec74b806a0fb2af437bfa9edbb5a71f9da))
* **proyectos:** agregar barra de búsqueda de tareas por nombre y número ([#359](https://github.com/soteiro/cassandra/issues/359)) ([bf44891](https://github.com/soteiro/cassandra/commit/bf44891d8ad490df239cbeaf9eaeea52261ce0bd))
* tabla empresas y tipos de relación en CRM, buscadores y captura rápida de tareas ([477a33b](https://github.com/soteiro/cassandra/commit/477a33b686869d177d13e31b3f8a7d1eacaf1d72))


### Bug Fixes

* **crm:** corregir NG0602 en PersonaModal, backfill de empresas y edición inline ([#510](https://github.com/soteiro/cassandra/issues/510), [#511](https://github.com/soteiro/cassandra/issues/511)) ([0f6df53](https://github.com/soteiro/cassandra/commit/0f6df532a0473cd0d9429c5f16b967d2fc7e08d6))

## [0.43.0](https://github.com/soteiro/cassandra/compare/v0.42.0...v0.43.0) (2026-12-30)


### Features

* **server:** enlazar servidor HTTP en 127.0.0.1 por defecto y soportar variable HOST ([6cccdaa](https://github.com/soteiro/cassandra/commit/6cccdaa93d2d533ca41ce012bf783bdb3f05f0fc))
* **server:** enlazar servidor HTTP en 127.0.0.1 por defecto y soportar variable HOST ([c9ab17e](https://github.com/soteiro/cassandra/commit/c9ab17eee5ba8d2b2662b542e0004919408bf785))

## [0.42.0](https://github.com/soteiro/cassandra/compare/v0.41.1...v0.42.0) (2026-12-30)


### Features

* **analiticas:** agregar analíticas comerciales y mover API Docs a Configuración ([5bf9c16](https://github.com/soteiro/cassandra/commit/5bf9c16ef08cfc5615d3fc24ce5bc512e8c9fe9b))
* **analiticas:** mostrar tiempo real vs. estimado en esfuerzo por proyecto ([14e7488](https://github.com/soteiro/cassandra/commit/14e7488c6954a5ccf9173a7985687c74a4f5f6b8))
* **analiticas:** mostrar tiempo real vs. estimado en esfuerzo por proyecto ([4dbcfab](https://github.com/soteiro/cassandra/commit/4dbcfab91c510a7c4e1977248e62b759a8433ba3))
* **bitacora:** separar Bitácora Personal del módulo CRM ([89753e8](https://github.com/soteiro/cassandra/commit/89753e8229980da284e1ce90cbd84b57bdac28b6))
* **crm:** CRM comercial freelance, oportunidades, vínculos y analíticas ([#501](https://github.com/soteiro/cassandra/issues/501)) ([f3e554c](https://github.com/soteiro/cassandra/commit/f3e554cee78d7f4a1630a08b2fdf45cd8a8bc774))
* **crm:** evolucionar contactos, interacciones y UI comercial de consulta rápida ([530ef11](https://github.com/soteiro/cassandra/commit/530ef1182e01232eb7be5f73f166ecf54532f6ab))
* **crm:** implementar oportunidades comerciales y cierre post-mortem ([1bd8b75](https://github.com/soteiro/cassandra/commit/1bd8b7559349c2d8d6ab1136d82fbdad5b6a19f1))
* **crm:** vincular contactos CRM con proyectos y tareas ([2df1217](https://github.com/soteiro/cassandra/commit/2df1217dfb97e863c60c6dd153d7cb6b27b69da7))


### Bug Fixes

* **crm:** limpiar displayedItem al eliminar interacción y ajustar selector E2E en Bitácora ([bbfe336](https://github.com/soteiro/cassandra/commit/bbfe336851c59906332dfb5a13fa2673cd24e069))
* **tareas:** tolerar descripcion, comentario y prioridad NULL al leer tareas ([53eef64](https://github.com/soteiro/cassandra/commit/53eef642268ea6bb493eb79034e8de465154fd26))

## [0.41.1](https://github.com/soteiro/cassandra/compare/v0.41.0...v0.41.1) (2026-12-27)


### Bug Fixes

* **analiticas:** alinear equilibrio, ratios reales y etiquetas en RentabilidadPanel ([a831ac0](https://github.com/soteiro/cassandra/commit/a831ac035d13764d9c6c495b94273b8ba6004222))
* **analiticas:** alinear equilibrio, ratios reales y etiquetas en RentabilidadPanel ([8a51fae](https://github.com/soteiro/cassandra/commit/8a51faed92d2663ceb51ad6e0527acd3c29f3940))

## [0.41.0](https://github.com/soteiro/cassandra/compare/v0.40.0...v0.41.0) (2026-12-27)


### Features

* **analiticas:** agregar tiempo real, tarifa real y actividad de agente MCP en rentabilidad ([a5cb033](https://github.com/soteiro/cassandra/commit/a5cb033c36cae9e6520a6adf9200db64f0da390d))
* **analiticas:** calcular capacidad vendible y techo de ingresos a 30d ([e2a8d64](https://github.com/soteiro/cassandra/commit/e2a8d642762df00ee56727a72d045de36ae94901))
* **analiticas:** calcular egresos y punto de equilibrio en horas en rentabilidad ([4f3b072](https://github.com/soteiro/cassandra/commit/4f3b07209db1715fd7409561062e29c3913d384c))
* **analiticas:** capacidad vendible y techo de ingresos a 30d ([#485](https://github.com/soteiro/cassandra/issues/485)) ([68c6f36](https://github.com/soteiro/cassandra/commit/68c6f36184d8af8c984c80be69c6629bc4b3961b))
* **analiticas:** mostrar comparativa de tarifa real y badges MCP en RentabilidadPanel ([3b1d854](https://github.com/soteiro/cassandra/commit/3b1d854e76cbf968dcdbc7838e0f2ac28c3a70d6))
* **analiticas:** mostrar tarjeta de capacidad vendible en RentabilidadPanel ([749cf3c](https://github.com/soteiro/cassandra/commit/749cf3c0b7879eb575dfb78e5964ff3f8633a86f))
* **analiticas:** mostrar tarjeta de punto de equilibrio en RentabilidadPanel ([0d4bd10](https://github.com/soteiro/cassandra/commit/0d4bd1085c8410cbe538da81d0a419e064fe2e45))
* **analiticas:** punto de equilibrio en horas en rentabilidad ([#484](https://github.com/soteiro/cassandra/issues/484)) ([cc8b5f3](https://github.com/soteiro/cassandra/commit/cc8b5f3d1f55ea3cff714ce53208742096cf672a))
* **analiticas:** tarifa real y apalancamiento con agente MCP en rentabilidad ([#486](https://github.com/soteiro/cassandra/issues/486)) ([7d7c9b4](https://github.com/soteiro/cassandra/commit/7d7c9b42cb3ec46b6b833686b451cc92cd5d6837))

## [0.40.0](https://github.com/soteiro/cassandra/compare/v0.39.0...v0.40.0) (2026-12-27)


### Features

* **analiticas:** agregar endpoint de rentabilidad por proyecto padre ([b807d76](https://github.com/soteiro/cassandra/commit/b807d760f8011372123684d61d322977b1318a79))
* **analiticas:** cruce de tiempo estimado vs. revenue por proyecto y separación de pestañas ([de558e5](https://github.com/soteiro/cassandra/commit/de558e5588a2e56cafa3de44295965319b0379a3))
* **analiticas:** separar pestañas por escala temporal e integrar panel de rentabilidad ([9dbc925](https://github.com/soteiro/cassandra/commit/9dbc9256a7bebd2c25b7fa96c21db7d44a712dda))
* **finanzas:** agregar selector de proyecto padre para ingresos ([d4f1501](https://github.com/soteiro/cassandra/commit/d4f150157c300227aa31a36f5177b0eba8f42930))
* **finanzas:** vincular movimientos de plantilla a proyectos padre ([aea1f7d](https://github.com/soteiro/cassandra/commit/aea1f7dc6f7147158fd2ed5598f78bcb0a640c8c))


### Bug Fixes

* **project-card:** remove unused LucideFolder import ([2f8f51b](https://github.com/soteiro/cassandra/commit/2f8f51b1cea3846fceb0833a761ea3bb055e4094))
* **project-card:** remove unused LucideFolder import ([cf14b2f](https://github.com/soteiro/cassandra/commit/cf14b2f6e4c816298f9fb85f928af238c823514b))

## [0.39.0](https://github.com/soteiro/cassandra/compare/v0.38.0...v0.39.0) (2026-12-22)


### Features

* **home:** agregar widget de agenda del día y reordenar layout ([51ee178](https://github.com/soteiro/cassandra/commit/51ee1786b22ec88a2011574b2f65b27c8a5ae223))
* **home:** agregar widget de agenda del día y reordenar layout ([f07221f](https://github.com/soteiro/cassandra/commit/f07221f465666af9eaa6b4913e0adb4c147af65c))

## [0.38.0](https://github.com/soteiro/cassandra/compare/v0.37.0...v0.38.0) (2026-12-21)


### Features

* **proyectos:** agregar estados Mantenimiento y Legacy ([c8ef70e](https://github.com/soteiro/cassandra/commit/c8ef70e2b0a4ba78950bdd6760ed855c944fc16c))
* **proyectos:** agregar estados Mantenimiento y Legacy ([eca9a92](https://github.com/soteiro/cassandra/commit/eca9a927a542626c720b815a1f0bbb6f149f6117))


### Bug Fixes

* **mcp:** acortar instrucciones con disparo por .cassandra-memory.json ([400f36c](https://github.com/soteiro/cassandra/commit/400f36ce04d963e087dde2da928d626710a0455d))
* **mcp:** acortar instrucciones con disparo por .cassandra-memory.json ([a75f4bc](https://github.com/soteiro/cassandra/commit/a75f4bcf9e482d3e7293cf323e6df656454e5d8b))

## [0.37.0](https://github.com/soteiro/cassandra/compare/v0.36.1...v0.37.0) (2026-12-19)


### Features

* **mcp:** exponer skill cassandra-memory vía Skills over MCP ([af6aec7](https://github.com/soteiro/cassandra/commit/af6aec7c260bbf1a0c8fa5a18c9e8e68b972a194))
* **mcp:** exponer skill cassandra-memory vía Skills over MCP ([be650a5](https://github.com/soteiro/cassandra/commit/be650a559ad432cbbbc97d696b4975dbd531bddd))

## [0.36.1](https://github.com/soteiro/cassandra/compare/v0.36.0...v0.36.1) (2026-12-17)


### Bug Fixes

* **demo:** usar gemini-3.5-flash-lite y conservar thoughtSignature ([1f5e6ac](https://github.com/soteiro/cassandra/commit/1f5e6ac695ff21c9cfb37b53ad6a9b6c14b8fe07))
* **demo:** usar gemini-3.5-flash-lite y conservar thoughtSignature ([6b49ddf](https://github.com/soteiro/cassandra/commit/6b49ddf6d7fcf3a7d6b9c6964cddf9afa7f31d5c))

## [0.36.0](https://github.com/soteiro/cassandra/compare/v0.35.0...v0.36.0) (2026-12-17)


### Features

* **demo:** agregar transicion de entrada y salida al drawer MCP ([a7355a4](https://github.com/soteiro/cassandra/commit/a7355a4331e429aa86f4ce11747254b6777c1293))


### Bug Fixes

* **demo:** agregar skill MCP, corregir esquema Gemini y prevalidar escrituras ([df6ea03](https://github.com/soteiro/cassandra/commit/df6ea0320e19b41a52af252dacfd052eb8a690e6))
* **demo:** aplicar transparencia y blur al backdrop del drawer MCP ([32f2468](https://github.com/soteiro/cassandra/commit/32f246843746aad37b87cb7eec627891980affb7))
* **demo:** corregir /demo-agent, esquema Gemini, skill MCP y transición del drawer ([47c1a81](https://github.com/soteiro/cassandra/commit/47c1a815ca5457dfd6d61ca36066d83d84cfebc3))
* **demo:** permitir mismo origen y dominio propio en /demo-agent ([eccb489](https://github.com/soteiro/cassandra/commit/eccb4894dafe8ccfe56404cf54dfc7ecd2cadc5a))

## [0.35.0](https://github.com/soteiro/cassandra/compare/v0.34.0...v0.35.0) (2026-12-16)


### Features

* **demo:** agente MCP interactivo para la demo en Cloudflare Pages ([5238703](https://github.com/soteiro/cassandra/commit/5238703409de0dc318c7bd9948356822d46f3554))
* **demo:** agregar motor MCP en navegador y escenarios guiados ([a9d5938](https://github.com/soteiro/cassandra/commit/a9d59387237b2cc3d3e5cad83ba6effa0875217b))
* **demo:** agregar Pages Function /demo-agent con Gemini Flash y fallback Workers AI ([cf7994b](https://github.com/soteiro/cassandra/commit/cf7994b92be203b853f5efb0adbf4e0ec2cf6f5a))
* **demo:** agregar panel UI Agente MCP con confirmacion y refresco en vivo ([6087854](https://github.com/soteiro/cassandra/commit/608785420dd9b2e63b2e0aa25678bf4b9d1e53fd))

## [0.34.0](https://github.com/soteiro/cassandra/compare/v0.33.0...v0.34.0) (2026-12-15)


### Features

* **mobile:** migrar a Capacitor 9 y Android SDK 37 ([3a612cf](https://github.com/soteiro/cassandra/commit/3a612cff0d6f0fb212a211fada6a3808cd500fd2))
* **mobile:** migrar a Capacitor 9 y Android SDK 37 ([9ec13b1](https://github.com/soteiro/cassandra/commit/9ec13b16b39ff83b0c8d72d1efff782719ff2f25))


### Bug Fixes

* **deps:** actualizar Capacitor a 8.7.1 y resolver alertas restantes ([9cb7cc4](https://github.com/soteiro/cassandra/commit/9cb7cc40cf8601c1b8bba12fdbb2daf658dec493))
* **deps:** actualizar dependencias vulnerables en backend y frontend ([57f8857](https://github.com/soteiro/cassandra/commit/57f8857baaa8d219953b7146a533f6f5d428031f))
* **deps:** resolver alertas de Dependabot en backend y frontend ([16a2e26](https://github.com/soteiro/cassandra/commit/16a2e26cab4ca613ac151c00a4e9fd7681f30cd5))

## [0.33.0](https://github.com/soteiro/cassandra/compare/v0.32.0...v0.33.0) (2026-12-15)


### Features

* **config:** agregar gestión y validación de llaves de cifrado CRM ([16e336b](https://github.com/soteiro/cassandra/commit/16e336ba354750d683bdeca4528c156f6d15228f))
* **crm:** agregar migración reanudable y rotación de llaves del CRM ([dbf14da](https://github.com/soteiro/cassandra/commit/dbf14da0853f11cfcef24cdafe1342a36799d63b))
* **crm:** cifrar datos del CRM en backend con migración regresiva ([#154](https://github.com/soteiro/cassandra/issues/154)) ([bdc24da](https://github.com/soteiro/cassandra/commit/bdc24da7b2cc05ffc9c65b2cd41797714dd7bc8b))
* **crm:** cifrar personas, interacciones, reflexiones y limpiar logs ([1d46dcd](https://github.com/soteiro/cassandra/commit/1d46dcd07157e0ba19f31a27a212200eaf57c4c1))
* **crm:** implementar cifrado autenticado AES-256-GCM versionado ([74a9d75](https://github.com/soteiro/cassandra/commit/74a9d756e063e27ac6776c646e57423f24105c2e))


### Bug Fixes

* **crm:** remove size parameter from avatar URLs in persona card and CRM page ([987fe98](https://github.com/soteiro/cassandra/commit/987fe98c16b77df232137a59306f08934295fea5))

## [0.32.0](https://github.com/soteiro/cassandra/compare/v0.31.0...v0.32.0) (2026-12-14)


### Features

* **tareas:** agregar autofetch cada 5 min en vistas de tareas ([8482b61](https://github.com/soteiro/cassandra/commit/8482b61a8002244dfb6a96c9122c579dd4870ed4))
* **tareas:** autoajustar altura de textareas en modal con field-sizing-content ([c4c6da9](https://github.com/soteiro/cassandra/commit/c4c6da9937547883dcf09377a0b3f3643c57fa6a))
* **tareas:** autofetch cada 5 min y autoajuste de textareas en modal ([a70bf8c](https://github.com/soteiro/cassandra/commit/a70bf8cca7ff0e19525e25ef12fa144216ecf46f))

## [0.31.0](https://github.com/soteiro/cassandra/compare/v0.30.1...v0.31.0) (2026-12-06)


### Features

* **notas:** captura rápida en command bar con selector de tareas y Markdown ([70666c0](https://github.com/soteiro/cassandra/commit/70666c03c07ae6ee446d641f7211e484b1fd83ee))
* **notas:** captura rápida en command bar con selector de tareas y Markdown ([69c3f79](https://github.com/soteiro/cassandra/commit/69c3f79ec8ca77b43fafd5677bc2c30da4ec74c9))
* **revision:** agregar pulso del sistema, reincidencia de estancadas y alineación de proyectos ([61e3af8](https://github.com/soteiro/cassandra/commit/61e3af803f8a88b7ac98954bda45a89da5e0680a))
* **revision:** pulso del sistema, reincidencia de estancadas y alineación de proyectos ([2c0261d](https://github.com/soteiro/cassandra/commit/2c0261d5ae0779e6a4984157b86759fa13aa5ceb))
* **tareas:** registrar tiempo real y cruce estimado vs real en analíticas ([4252425](https://github.com/soteiro/cassandra/commit/42524253061eb2a5693cb4bd931a727a32b56ac4))
* **tareas:** registrar tiempo real y cruce estimado vs real en analíticas ([bd86107](https://github.com/soteiro/cassandra/commit/bd861076d770ca0873697f6d93a5cb75868e81a2))

## [0.30.1](https://github.com/soteiro/cassandra/compare/v0.30.0...v0.30.1) (2026-12-03)


### Bug Fixes

* **analiticas:** evitar desbordamiento de grilla y calcular presupues… ([4a4b405](https://github.com/soteiro/cassandra/commit/4a4b4057f932811ca26838d3c8b67f3b063d2a8c))
* **analiticas:** evitar desbordamiento de grilla y calcular presupuesto mensual por mes unico ([9593c61](https://github.com/soteiro/cassandra/commit/9593c61eeb042074c114e540a84d080912acf79f))

## [0.30.0](https://github.com/soteiro/cassandra/compare/v0.29.0...v0.30.0) (2026-12-03)


### Features

* **analiticas:** agregar módulo de analíticas (/analiticas) ([f3cdea0](https://github.com/soteiro/cassandra/commit/f3cdea0774d9d0a9f03b67da68fe8e782416c513))
* **analiticas:** agregar modulo de analiticas de tareas, logs y finanzas ([d38808e](https://github.com/soteiro/cassandra/commit/d38808ec6cd0dd2f1c5c9d96de23a47fcd3ed2fc))

## [0.29.0](https://github.com/soteiro/cassandra/compare/v0.28.1...v0.29.0) (2026-12-02)


### Features

* **frontend:** agregar recarga manual a las vistas ([60e51ef](https://github.com/soteiro/cassandra/commit/60e51efdbf4d022d6b4505f9390e805ecb5b22ef))
* **frontend:** recarga manual en Proyectos, Finanzas, CRM y Calendario ([8892061](https://github.com/soteiro/cassandra/commit/88920618f7aff9a2438f479a6ab9a526c9b49c02))

## [0.28.1](https://github.com/soteiro/cassandra/compare/v0.28.0...v0.28.1) (2026-11-27)


### Performance Improvements

* **demo:** acelerar la primera carga de la demo ([1b6502b](https://github.com/soteiro/cassandra/commit/1b6502b4e4a1641399db1ee1cc834ff2cc8a3bbe))
* **demo:** acelerar la primera carga de la demo ([d6f7256](https://github.com/soteiro/cassandra/commit/d6f72564061bf656a9da281a811d1038a9dcf9a6))

## [0.28.0](https://github.com/soteiro/cassandra/compare/v0.27.1...v0.28.0) (2026-11-27)


### Features

* **demo:** demo de portafolio con API simulada en el navegador ([b60162b](https://github.com/soteiro/cassandra/commit/b60162b0ac4bbd7db6955d61b8f67edcdc8dc04d))
* **demo:** demo de portafolio con API simulada en el navegador ([83874d6](https://github.com/soteiro/cassandra/commit/83874d6b6ea243be0b548db0c96f49977e02a0f6))

## [0.27.1](https://github.com/soteiro/cassandra/compare/v0.27.0...v0.27.1) (2026-11-23)


### Bug Fixes

* **calendario:** liberar bloques de tareas terminadas ([#308](https://github.com/soteiro/cassandra/issues/308)) ([f69cd2b](https://github.com/soteiro/cassandra/commit/f69cd2b9716808261dbb04a035454a3ed3099317))
* **calendario:** liberar bloques de tareas terminadas ([#308](https://github.com/soteiro/cassandra/issues/308)) ([e36d3c0](https://github.com/soteiro/cassandra/commit/e36d3c0a18c46bc8e0a8cbbc1240b4eba721bb7b))

## [0.27.0](https://github.com/soteiro/cassandra/compare/v0.26.0...v0.27.0) (2026-11-22)


### Features

* **mcp:** leer notas de proyecto con buscar_notas ([7250391](https://github.com/soteiro/cassandra/commit/72503912089255fb514622ef9c2aad950ff5fa4b))
* **mcp:** leer notas de proyecto con buscar_notas ([d7722d1](https://github.com/soteiro/cassandra/commit/d7722d121906b9c25a1f161d22b418edfb1624b8))
* **proyectos:** desplegar Project logs en la misma lista ([4db0181](https://github.com/soteiro/cassandra/commit/4db0181b7ba068de607ff16fe27731925e3bfb76))
* **proyectos:** desplegar Project logs en la misma lista con details ([e712432](https://github.com/soteiro/cassandra/commit/e71243225cbcc8aca55495b4d821c21cde41985b))


### Bug Fixes

* **proyectos:** enhance project log entry layout and button functionality ([7ef5f50](https://github.com/soteiro/cassandra/commit/7ef5f50ae2cd0e8eef109a3bfb0c04f5dd7ba98c))

## [0.26.0](https://github.com/soteiro/cassandra/compare/v0.25.0...v0.26.0) (2026-11-19)


### Features

* **home:** enhance task filtering by project and add loading state for task details ([6fb8942](https://github.com/soteiro/cassandra/commit/6fb8942a27a12973c823d7e087f526c12e5f08fc))


### Bug Fixes

* **home, proyectos:** clean up HTML structure and formatting for consistency ([b4b7b52](https://github.com/soteiro/cassandra/commit/b4b7b52a9af26470b254f00e06235996450fad65))

## [0.25.0](https://github.com/soteiro/cassandra/compare/v0.24.0...v0.25.0) (2026-11-18)


### Features

* **api-keys:** add global keys for PM assistants and listar_proyectos ([5a6704e](https://github.com/soteiro/cassandra/commit/5a6704eefc3588f966fd730f97d5f013991b65f4))
* **api-keys:** add global keys for PM assistants and listar_proyectos ([96c81be](https://github.com/soteiro/cassandra/commit/96c81be4882b9662975512c349d68039df6cbf74))

## [0.24.0](https://github.com/soteiro/cassandra/compare/v0.23.0...v0.24.0) (2026-11-17)


### Features

* **api-keys:** enhance dialog functionality and styling ([77de91c](https://github.com/soteiro/cassandra/commit/77de91c9379dc0a95ae35dbf32610a9b59024da4))
* **api-keys:** enhance key item display with animated details and improved focus styles ([49b648f](https://github.com/soteiro/cassandra/commit/49b648f99a0b3ac9746a019c6cba37d72fc7ddff))
* **calendario:** add current time marker and improve scrolling behavior ([000aa8c](https://github.com/soteiro/cassandra/commit/000aa8c9a65f7a06bfc7925d8fc20efd48d4bf4e))
* **calendario:** reserve work blocks from the app and open task details ([109a0bc](https://github.com/soteiro/cassandra/commit/109a0bc5fc3d4c05a7a0e8bc33b366423bb2ece3))
* **calendario:** reserve work blocks from the app and open task details ([783e460](https://github.com/soteiro/cassandra/commit/783e4608ba28a5b4d561f31bafa3561ac81a1d4d))
* **styles:** refactor button and field styles for improved consistency and accessibility ([a2d7546](https://github.com/soteiro/cassandra/commit/a2d754680a72ac4e39555425958043105278616a))

## [0.23.0](https://github.com/soteiro/cassandra/compare/v0.22.0...v0.23.0) (2026-11-16)


### Features

* **calendario:** overnight activities, same-owner clashes and work time ([c96923d](https://github.com/soteiro/cassandra/commit/c96923d95f715d8890db879c911c317ff0294c03))
* **calendario:** overnight activities, same-owner clashes and work time ([6ae5308](https://github.com/soteiro/cassandra/commit/6ae530885f48b10ee611e1cde302d1f13d5f54b2))

## [0.22.0](https://github.com/soteiro/cassandra/compare/v0.21.0...v0.22.0) (2026-11-16)


### Features

* **api-keys:** edit a key's permissions without issuing a new one ([dbfc7eb](https://github.com/soteiro/cassandra/commit/dbfc7ebb3f5f564c7b6bd640f9c4ff89d8ef48b3))
* **calendario:** show planned work blocks and set up planning ([7d5187a](https://github.com/soteiro/cassandra/commit/7d5187a17e43127125856cc7c9cbdfba28e90d40))
* **calendario:** show planned work blocks and set up planning ([16d806b](https://github.com/soteiro/cassandra/commit/16d806b4b013dc97ed46cc82bac1e1bf91f88bb1))
* **mcp:** plan tasks in free calendar time as a PM ([aae2c89](https://github.com/soteiro/cassandra/commit/aae2c8941d394e50374b75000d0a3016ffe9f895))
* **mcp:** plan tasks in free calendar time as a PM ([aac21d9](https://github.com/soteiro/cassandra/commit/aac21d90e20f6e832c7d918adf52957d87293e94))


### Bug Fixes

* **api-keys:** don't call scrollIntoView where the DOM lacks it ([ec7831b](https://github.com/soteiro/cassandra/commit/ec7831b46267dc7be762969999bf3b7724250790))
* **api-keys:** don't call scrollIntoView where the DOM lacks it ([41cbeb6](https://github.com/soteiro/cassandra/commit/41cbeb6b853d4ccc8f60c4340ca42a35c21a8a59))

## [0.21.0](https://github.com/soteiro/cassandra/compare/v0.20.0...v0.21.0) (2026-11-15)


### Features

* agrega cuatro temas a configuracion ([da964b1](https://github.com/soteiro/cassandra/commit/da964b17e2a2cd79ff3547a3c84e73b40ac7593d))
* agrega cuatro temas en Configuración ([afc6f8e](https://github.com/soteiro/cassandra/commit/afc6f8ece261d5ea68cc37069be44161e4fd4fbb))


### Bug Fixes

* **calendario:** align the week day headers with the grid columns ([1b342e7](https://github.com/soteiro/cassandra/commit/1b342e763fb50763c68d9c6089d48188b85cb964))
* **calendario:** endless repeats, compact controls and aligned week view ([126150c](https://github.com/soteiro/cassandra/commit/126150c12b0ccaa8388ec1490dd4927d2ebd83c2))
* **calendario:** repeat activities forever and fix the activity form layout ([77342f1](https://github.com/soteiro/cassandra/commit/77342f195a6a98b1078283d4a3606a92cfbfae62))

## [0.20.0](https://github.com/soteiro/cassandra/compare/v0.19.3...v0.20.0) (2026-11-14)


### Features

* **calendario:** add dates to tasks and projects and the calendar API ([cc3385e](https://github.com/soteiro/cassandra/commit/cc3385e914a5ebcb3f98bbda61d696c9d7bd3429))
* **calendario:** add the calendar page ([e0af648](https://github.com/soteiro/cassandra/commit/e0af64857e7ce56f5c9907b74b3e6b8c319e31f5))
* **calendario:** calendar with deadlines, shifts and activities ([7f2f047](https://github.com/soteiro/cassandra/commit/7f2f0472cf068a3e58aa79d7b33e9a62e8c371ab))
* **calendario:** edit calendars and choose from more colors ([75c1efd](https://github.com/soteiro/cassandra/commit/75c1efd02daa5d9286b5078b5904837045c210d1))
* **tareas:** edit start and due dates of tasks and projects ([03bb3f7](https://github.com/soteiro/cassandra/commit/03bb3f790053e147ba4ed97ffd3473783d77ee5c))


### Bug Fixes

* **calendario:** wrap the layer filters on phones ([bcf049b](https://github.com/soteiro/cassandra/commit/bcf049bf858ad060b76a248498dadfee31e742f7))

## [0.19.3](https://github.com/soteiro/cassandra/compare/v0.19.2...v0.19.3) (2026-11-02)


### Bug Fixes

* **android:** readable select list without the Capacitor logo ([ae76487](https://github.com/soteiro/cassandra/commit/ae764871407955e8458af12ce68fc474301ade37))
* **android:** stop native views from inheriting the splash background ([5c4b3d7](https://github.com/soteiro/cassandra/commit/5c4b3d7c2a89f0fe110fa73eec58dec6a7d8e736))
* **android:** stop native views from inheriting the splash background ([5f6906f](https://github.com/soteiro/cassandra/commit/5f6906fc020982b920ae6d4db12c9d50d8dd3ac4))

## [0.19.2](https://github.com/soteiro/cassandra/compare/v0.19.1...v0.19.2) (2026-11-02)


### Bug Fixes

* **android:** follow the appearance in system bars and native selects ([0b4d5b8](https://github.com/soteiro/cassandra/commit/0b4d5b8c3b792aaf1d16f8f51ba2470176a3e337))
* **android:** follow the appearance in system bars and native selects ([bffaebb](https://github.com/soteiro/cassandra/commit/bffaebbffcbf63a83f2066c28de0ef5c611d3565))

## [0.19.1](https://github.com/soteiro/cassandra/compare/v0.19.0...v0.19.1) (2026-11-02)


### Bug Fixes

* **frontend:** remove redundant optional chaining flagged by NG8107 ([a3b03c8](https://github.com/soteiro/cassandra/commit/a3b03c86cfe40c272aba42fe1848395829d644df))
* **frontend:** remove redundant optional chaining flagged by NG8107 ([4aaa6ed](https://github.com/soteiro/cassandra/commit/4aaa6edb3e49585861114ae4de3a0f94d40c00e8))

## [0.19.0](https://github.com/soteiro/cassandra/compare/v0.18.0...v0.19.0) (2026-10-29)


### Features

* **ticktick:** add read-only today tasks and personal OAuth connections ([13e4486](https://github.com/soteiro/cassandra/commit/13e448676f471390ff8f27338ada649303f9d5b7))
* **ticktick:** tareas de hoy e Inbox en Home ([34430b4](https://github.com/soteiro/cassandra/commit/34430b439d9e60b885351c12b0467375cdda0aff))

## [0.18.0](https://github.com/soteiro/cassandra/compare/v0.17.0...v0.18.0) (2026-10-28)


### Features

* **mcp:** crear y consultar tareas por proyecto ([5d6d575](https://github.com/soteiro/cassandra/commit/5d6d575d333a9f9494ef5aa0365cc33f525bb414))
* **mcp:** create and read project tasks ([771ee65](https://github.com/soteiro/cassandra/commit/771ee658e1a8ae654c8eda351eb162570814903b))


### Bug Fixes

* add semanaARevisar function and integrate into SemanaWidget ([6239695](https://github.com/soteiro/cassandra/commit/62396955576ddde24e287070ac8cd623c4197707))

## [0.17.0](https://github.com/soteiro/cassandra/compare/v0.16.2...v0.17.0) (2026-10-28)


### Features

* enhance forecast section UI with improved layout and styling ([62a71d5](https://github.com/soteiro/cassandra/commit/62a71d53af4fe3109981f5ed8eb0495e0b58cc7a))

## [0.16.2](https://github.com/soteiro/cassandra/compare/v0.16.1...v0.16.2) (2026-10-26)


### Bug Fixes

* update dependencies ([9658dae](https://github.com/soteiro/cassandra/commit/9658daeea0b683f7341385c71cd56267a36e6620))
* update dependencies ([68a301d](https://github.com/soteiro/cassandra/commit/68a301dda16375bc0db1aecece48ba17bf77e873))

## [0.16.1](https://github.com/soteiro/cassandra/compare/v0.16.0...v0.16.1) (2026-10-26)


### Bug Fixes

* update color tokens and theme variables for improved access… ([cc486aa](https://github.com/soteiro/cassandra/commit/cc486aa42a52430acfb3e3a9daf8f82d52609dbf))

## [0.16.0](https://github.com/soteiro/cassandra/compare/v0.15.0...v0.16.0) (2026-10-26)


### Features

* semantic color tokens ([1512a87](https://github.com/soteiro/cassandra/commit/1512a8797dc85948b8b1dedb43d738116ed7e0d2))

## [0.15.0](https://github.com/soteiro/cassandra/compare/v0.14.0...v0.15.0) (2026-10-21)


### Features

* **memory-mcp:** resolver la key por proyecto con un MCP global ([7e59d99](https://github.com/soteiro/cassandra/commit/7e59d994f14bf26fc84255b9c17aa5e653e0a9a5))
* **memory-mcp:** resolver la key por proyecto con un MCP global ([bf7e09c](https://github.com/soteiro/cassandra/commit/bf7e09c39fd0d78b03e434f95345f38be35e840e))

## [0.14.0](https://github.com/soteiro/cassandra/compare/v0.13.0...v0.14.0) (2026-10-18)


### Features

* **project-logs:** separar la bitácora de los documentos ([4c6bddd](https://github.com/soteiro/cassandra/commit/4c6bdddbb41c99473e60cf46414e9308d9b64f15))
* **project-logs:** separar la bitácora de los documentos ([cde654c](https://github.com/soteiro/cassandra/commit/cde654c3fe8518f64c748eeaf05c64efcad089cf))

## [0.13.0](https://github.com/soteiro/cassandra/compare/v0.12.0...v0.13.0) (2026-10-18)


### Features

* **api-keys:** add API key management functionality ([21f11db](https://github.com/soteiro/cassandra/commit/21f11dbe022eb7999f500ce7ac3688c8a57237a7))
* **api-keys:** add API key management functionality ([a4e761e](https://github.com/soteiro/cassandra/commit/a4e761e52da66e926340e4f680f28afe70c0ebaf))

## [0.12.0](https://github.com/soteiro/cassandra/compare/v0.11.0...v0.12.0) (2026-10-16)


### Features

* integrate Lucide icons into toast notifications and add license file ([3610e5f](https://github.com/soteiro/cassandra/commit/3610e5f4ad9a289845484321c6c3dff74514c2ca))


### Bug Fixes

* integrate Lucide icons into toast notifications and add license… ([20b595a](https://github.com/soteiro/cassandra/commit/20b595a6546c7801f0da1962a1bd51c59d618e0a))

## [0.11.0](https://github.com/soteiro/cassandra/compare/v0.10.0...v0.11.0) (2026-10-15)


### Features

* added lista deseos ui ([5d6bb6a](https://github.com/soteiro/cassandra/commit/5d6bb6a360857158d5cf4390f3e18aa3bea8d30e))
* added migration database to wish list, added column gasto real ([4368e08](https://github.com/soteiro/cassandra/commit/4368e088c156dbd3ae45de5474be86841ea90ae7))

## [0.10.0](https://github.com/soteiro/cassandra/compare/v0.9.0...v0.10.0) (2026-10-13)


### Features

* diagramas Mermaid en los documentos de proyecto ([b2384a1](https://github.com/soteiro/cassandra/commit/b2384a13c91d17828355dbfb5b54c9c066a8777f))
* **frontend:** diagramas Mermaid en los documentos de proyecto ([f6c3f35](https://github.com/soteiro/cassandra/commit/f6c3f35dcf3b38430d064ab0b844a9c63e4e8447))

## [0.9.0](https://github.com/soteiro/cassandra/compare/v0.8.0...v0.9.0) (2026-10-10)


### Features

* **backend:** pre-mortem en proyectos y documentos de retrospectiva ([889dbe2](https://github.com/soteiro/cassandra/commit/889dbe2913d8ef5a5b40b0cbf8ba891d1a7fb4cc))
* **backend:** revisión semanal y preferencias del usuario ([43e28b9](https://github.com/soteiro/cassandra/commit/43e28b94aa830a02e0d6be37e935c3a89c6ce5c1))
* **frontend:** límite de tareas en curso y «Ya lo hice» ([ba664f9](https://github.com/soteiro/cassandra/commit/ba664f9bb02cef360a6eb9f5dc677de72fbfa240))
* **frontend:** pre-mortem al crear proyectos y retrospectiva al cerrarlos ([ac41f1b](https://github.com/soteiro/cassandra/commit/ac41f1b3a7bbab1f67323340bdc1138e08c67070))
* **frontend:** revisión semanal guiada ([2344183](https://github.com/soteiro/cassandra/commit/23441831f31ba296797a49071b41b9b00e6e22b0))
* límite de tareas en curso y «Ya lo hice» ([11f058b](https://github.com/soteiro/cassandra/commit/11f058b62eacd6c50ab982b0fcd71d180ae525f9))
* pre-mortem al crear proyectos y retrospectiva al cerrarlos ([6e9423f](https://github.com/soteiro/cassandra/commit/6e9423fc18e13d5f2c0f47a516b74fd6e1f41670))
* pronósticos de proyectos y de planificación ([d21a274](https://github.com/soteiro/cassandra/commit/d21a274e29726d48fdd7b6a397c31b0aebbbb483))
* pronósticos de proyectos y de planificación ([1a935e9](https://github.com/soteiro/cassandra/commit/1a935e918b394665bdb104a37620bf1948a1b72c))
* revisión semanal guiada ([cc53259](https://github.com/soteiro/cassandra/commit/cc532599ecdf1c00a1fe69e2f1691472ece23856))

## [0.8.0](https://github.com/soteiro/cassandra/compare/v0.7.0...v0.8.0) (2026-10-09)


### Features

* ([#48](https://github.com/soteiro/cassandra/issues/48)) ([8de9313](https://github.com/soteiro/cassandra/commit/8de93138fb5ae937cdd71c2e12c7b18a3e6834ca))

## [0.7.0](https://github.com/soteiro/cassandra/compare/v0.6.3...v0.7.0) (2026-10-09)


### Features

* **backend:** registro de eventos y fecha de actualización ([61c409f](https://github.com/soteiro/cassandra/commit/61c409f547fc24f8d1c50903203f26b77d61e427))

## [0.6.3](https://github.com/soteiro/cassandra/compare/v0.6.2...v0.6.3) (2026-10-09)


### Bug Fixes

* **backend:** el rollback del deploy funciona con releases que migran la base ([#40](https://github.com/soteiro/cassandra/issues/40)) ([9c414a5](https://github.com/soteiro/cassandra/commit/9c414a594eb7dbc34130f5eb7aa9f21b4a0683c5))

## [0.6.2](https://github.com/soteiro/cassandra/compare/v0.6.1...v0.6.2) (2026-10-06)


### Bug Fixes

* please ([93d2ae9](https://github.com/soteiro/cassandra/commit/93d2ae97518237913420481eaa9d05abb778202d))

## [0.6.1](https://github.com/soteiro/cassandra/compare/v0.6.0...v0.6.1) (2026-10-06)


### Bug Fixes

* qa ([fe57c7a](https://github.com/soteiro/cassandra/commit/fe57c7a350724d6941922871259c8f61342d02d5))

## [0.6.0](https://github.com/soteiro/cassandra/compare/v0.5.3...v0.6.0) (2026-10-06)


### Features

* añadir indicadores visibles de carga durante navegación y solicitudes de datos ([7f29fa8](https://github.com/soteiro/cassandra/commit/7f29fa83cf5f9e5b58fe43f0dbfa0e5a62766b97))

## [0.5.3](https://github.com/soteiro/cassandra/compare/v0.5.2...v0.5.3) (2026-10-06)


### Bug Fixes

* add APK updater plugin for native Android app updates ([2e5e779](https://github.com/soteiro/cassandra/commit/2e5e7795fb87f1cbeb923b53e51490b740ddb208))

## [0.5.2](https://github.com/soteiro/cassandra/compare/v0.5.1...v0.5.2) (2026-10-06)


### Bug Fixes

* **frontend:** improve responsiveness of filters and buttons in various components ([9fbb779](https://github.com/soteiro/cassandra/commit/9fbb779b92eb7e00538675628221fa6b7ef156da))

## [0.5.1](https://github.com/soteiro/cassandra/compare/v0.5.0...v0.5.1) (2026-10-05)


### Bug Fixes

* **backend:** aislamiento entre usuarios en recursos referenciados ([140672c](https://github.com/soteiro/cassandra/commit/140672c5229eceef61b150902b6fb16d0ba4c728))
* **backend:** aislamiento entre usuarios en recursos referenciados ([5940e8d](https://github.com/soteiro/cassandra/commit/5940e8d2189244e54502bf7dd3ccf691f945009a))
* **backend:** códigos HTTP correctos para errores de la base y validaciones pendientes ([b88243c](https://github.com/soteiro/cassandra/commit/b88243cb14ac5a4e5fe20f0a6b7437987925adcd))
* **backend:** IP real solo desde proxies de confianza, errores sin SQL y unicidad por usuario ([e56a1cd](https://github.com/soteiro/cassandra/commit/e56a1cda26465fe2a42e108837534493b165784f))
* **backend:** sesión de usuarios eliminados y campos protegidos ([b636ccb](https://github.com/soteiro/cassandra/commit/b636ccb7000b3b7551a8def2189f2c2f8cb94ff6))

## [0.5.0](https://github.com/soteiro/cassandra/compare/v0.4.0...v0.5.0) (2026-10-04)


### Features

* **backend:** subcomando seed-demo con datos de ejemplo para QA ([087a08a](https://github.com/soteiro/cassandra/commit/087a08a09589ebe06f537538e153ef04bcccb25d))


### Bug Fixes

* **deploy:** aceptar s/si/y/yes al confirmar el cambio de producción ([626ec5e](https://github.com/soteiro/cassandra/commit/626ec5ea5f0f08d49a1a081960d87b77ca108c8f))
* **deploy:** cassandra_qa es dueño del esquema public de su base ([235814a](https://github.com/soteiro/cassandra/commit/235814a7822b58b44c171162561152fa41ba5618))
* **deploy:** cassandra_qa también es dueño de su base de datos ([ffc7dc4](https://github.com/soteiro/cassandra/commit/ffc7dc459d5c92cca44cfe8ab1caa789f467b18a))

## [0.4.0](https://github.com/soteiro/cassandra/compare/v0.3.0...v0.4.0) (2026-10-04)


### Features

* **backend:** administración de cuentas por CLI y CORS configurable ([807ff00](https://github.com/soteiro/cassandra/commit/807ff0053d8370f1dac3f9a12a6024019d40ebb6))
* **backend:** exigir un JWT_SECRET propio de al menos 32 caracteres ([5de29fb](https://github.com/soteiro/cassandra/commit/5de29fb44dc041d1de44de6c946f5281c4654dae))
* la app Android se conecta al servidor que elija cada usuario ([701ee17](https://github.com/soteiro/cassandra/commit/701ee17a6484ae1095a559541f0be931a524f91f))
* la app Android se conecta al servidor que elija cada usuario ([b79b1f5](https://github.com/soteiro/cassandra/commit/b79b1f5eca9eed154a4ea8e083374db28085903f))

## [0.3.0](https://github.com/soteiro/cassandra/compare/v0.2.1...v0.3.0) (2026-10-04)


### Features

* botón de buscar actualizaciones en la app Android ([a523fce](https://github.com/soteiro/cassandra/commit/a523fcebc9e4119b3a2849f0f01ff794e1bd3b4a))
* botón de buscar actualizaciones en la app Android ([f5a3f29](https://github.com/soteiro/cassandra/commit/f5a3f292b630c5551005f484e95fb0096ca00af3))

## [0.2.1](https://github.com/soteiro/cassandra/compare/v0.2.0...v0.2.1) (2026-10-04)


### Bug Fixes

* **ci:** build del APK en la release y recompilación manual por tag ([b6e7887](https://github.com/soteiro/cassandra/commit/b6e788750a202e420b46c7ef4e6fe674f4719a97))
* **ci:** build del APK en la release y recompilación manual por tag ([a930825](https://github.com/soteiro/cassandra/commit/a9308259a3e767b7e47971aa3080d3776cef9de0))

## [0.2.0](https://github.com/soteiro/cassandra/compare/v0.1.0...v0.2.0) (2026-10-04)


### Features

* build de release con versión, APK firmado y assets ([22459d2](https://github.com/soteiro/cassandra/commit/22459d2fb50261632d1a4591e9161345447a4747))
* build de release con versión, APK firmado y assets ([5a1f4b9](https://github.com/soteiro/cassandra/commit/5a1f4b996dc368e88e1c7c002b5f9794ba23aae5))
