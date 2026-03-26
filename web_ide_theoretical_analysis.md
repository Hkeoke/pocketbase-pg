# Análisis Teórico: Editor Web Integrado (IDE) para Edge Functions en PocketBase

## 1. Contexto y Visión del Producto
Históricamente, PocketBase ha destacado por su facilidad de uso al empacar una Base de Datos, Autenticación y API en un solo binario. Su principal debilidad "de cara al usuario" frente a gigantes de la industria como Supabase o Vercel, es que la escritura de lógica en el servidor (Edge Functions o Hooks) obliga al desarrollador a salir de la plataforma, utilizar un editor externo (como VS Code) y lidiar con despliegues manuales o sistemas de archivos (FTP, SSH).

**El Objetivo Estratégico:** Construir e integrar un **Web IDE** (Entorno de Desarrollo Integrado web) de manera nativa en el _Admin Dashboard_ (Svelte) de PocketBase.
Esta nueva herramienta transformará a la aplicación de un simple "Backend as a Service" a un ecosistema **"Serverless" Full-Stack cerrado**, permitiendo desarrollar, leer errores, previsualizar y autodesplegar módulos JavaScript directamente desde el navegador, bajando radicalmente la barrera de entrada y acelerando iteraciones de negocio.

---

## 2. Abstracción Arquitectónica y Componentes

El desarrollo del sistema exige una evolución en tres capas horizontales que deben dialogar de forma asíncrona:

### A. Capa de Datos (Backend en Go)
El núcleo fuerte donde reside nuestro control absoluto. Se extenderá la API HTTP interna de administración de PocketBase para exponer control programático (solo a Superusuarios) sobre el directorio de scripts.

*   **API de Archivos Virtuales**: 
    Se construirán endpoints RESTful que actuarán como puente entre el disco duro y el navegador.
    *   `GET /api/system/hooks`: Lee el contenido del nodo de red directorio `pb_hooks` y lo empaqueta.
    *   `POST /api/system/hooks`: Escribe archivos `.pb.js` directamente en el disco duro.
    *   `DELETE /api/system/hooks`: Elimina módulos obsoletos.
*   **Mecanismo de Auto-Despliegue (El Motor Silencioso)**: 
    Dado que PocketBase incluye nativamente el observador de metadatos `fsnotify`, no tendremos que reinventar la rueda para desplegar. En el momento exacto en que la API Guarde el archivo, una reacción en cadena provocará que la máquina virtual de JavaScript (`goja`) capture el cambio, expulse los módulos antiguos de memoria e instancie el nuevo `.pb.js` en menos de 50ms.

### B. Capa Lógica y Editor Engine (Mónaco)
El control de la inteligencia de código. Para ofrecer una estética a la altura de Supabase y asegurar retención de usuarios, un `textarea` tradicional es inaceptable. Se utilizará **Monaco Editor** (el núcleo informático puro que da vida a _Visual Studio Code_).

*   **Integración de _IntelliSense_ (La gran ventaja analítica)**:
    Como PocketBase ya autogenera internamente un diccionario TypeScript puro (`pb_data/types.d.ts`), haremos que Mónaco lea este archivo a través de la API para construir una topología semántica. Cuando el usuario escriba en el navegador `$app.dao().`, una sugerencia autocompletará las colecciones reales. Esto prevendrá errores en tiempo real limitando el tiempo perdido del usuario buscando en la documentación externa.

### C. Capa de Interfaz y UI (Frontend Svelte)
El _Admin UI_ actual no posee módulos complejos de diseño en división de pantallas. 
Requeriremos construir una "Split View" (Vista dividida paramétrica):
1.  **Sidebar (Izquierda)**: Un panel minimalista que mostrará un gestor de archivos vertical y botones de "New Function" y "Delete". Ocultable y expansible.
2.  **Lienzo de Escritura (Centro Derecha)**: Renderizará _Monaco_ asumiendo todo el protagonismo de la pantalla, respetando además la inyección adaptativa de Dark Mode y Light Mode dependiendo de la variable global CSS nativa de PB.

### D. Capa de Datos en Ejecución (El SDK del Servidor)
Uno de los atractivos principales a documentar en el IDE Web será cómo los usuarios interactúan con la Base de Datos. A diferencia de "Supabase Edge Functions" donde tienes que inicializar un cliente y hacer solicitudes HTTP externas lentas, aquí el IDE inyectará conocimiento sobre la constante global `$app`.
*   **Consultas Nativas a PostgreSQL a 0ms**: Dentro del IDE, el usuario podrá escribir funciones como `$app.findRecordById("users", "id")`, `$app.findAllRecords("posts", dbx.NewExp("views > 10"))`, o `$app.save(record)`. Todo esto es transpilado y ejecutado directamente al motor Go de base de datos sin latencia de red HTTP, logrando un rendimiento astronómicamente más alto que cualquier arquitectura Node/Deno tradicional.

---

## 3. Diagrama Esquemático de Control (Flujo de Carga Mínimo)

Aquí describimos un escenario real estándar desde que el usuario abré el navegador hasta que la base de datos reacciona:

```mermaid
sequenceDiagram
    participant User as Administrador
    participant UI as Svelte Web IDE
    participant Go as PocketBase Backend
    participant FS as Sistema de Archivos
    participant Goja as Máquina Virtual JS

    User->>UI: Abre la vista "Edge Functions"
    UI->>Go: Requiere GET /api/system/hooks
    Go->>FS: Escanea los archivos ".pb.js" en la raíz
    FS-->>Go: Retorna Listado (Array)
    Go-->>UI: Devuelve metadatos (JSON) en ms
    
    User->>UI: Escribe código usando IntelliSense e interactúa Guardando
    UI->>Go: Envía POST /api/system/hooks (payload = text/js)
    Go->>FS: Procesa e inyecta string al archivo
    FS-->>Goja: ¡Notifica FS Event (File Modified)!
    Goja->>Goja: Ejecuta recarga global (Hot Reload) silenciosa
    Go-->>UI: Confirmación de "Success (200 OK)"
    UI-->>User: Muestra Alerta Toast "Despliegue Exitoso"
```

---

## 4. Análisis Crítico: Riesgos y Mitigaciones

Desde el rol de ingeniería de sistemas no se puede planificar sin considerar los vectores de ataque. La manipulación de lógica del servidor abre brechas que vamos a blindar obligatoriamente.

1.  ### Ejecución Arbitraria de Código Silenciosa (RCE)
    **Riesgo:** Si un ciberdelincuente inyecta un `.pb.js` malicioso, se le otorgan permisos directos para borrar todas las tablas o secuestrar peticiones al vuelo mediante código router maliciosamente programado.
    **Mitigación:** Aseguraremos a nivel de controlador que la ruta de API diseñada incluya nativamente el `apis.RequireAdminAuth()`. Las colecciones e integraciones externas estarán restringidas únicamente a cuentas _Superuser_ verificadas por Base de Datos. Es imposible que un atacante inyecte a través de tokens públicos regulares.

2.  ### Escalamiento de Directorios (Path Traversal)
    **Riesgo:** Un payload del frontend podría nombrar al archivo como `../../etc/passwd` y solicitar al backend "sobrescribir" dicho sistema, provocando fugas catastróficas.
    **Mitigación:** Toda ruta de entrada (`fileName`) deberá ser sanitizada usando la directriz `filepath.Clean()` en Go con la aserción mandatoria de que ninguna estructura de _string_ pueda escapar o residir fuera del _CWD_ (`current working directory + /pb_hooks/`). 

---

## 5. El Camino a Seguir e Hitos (Roadmap Recomendado)

Como analista líder para este desarrollo, propongo atacar el plan en los siguientes 3 sprints medibles:

*   **Hito 1: Motor Central API.** Aislar backend e inyectar `api/funcs.go` conectándolo a los middlewares del Dashboard.
*   **Hito 2: Preparación del Motor Gráfico.** Instalación de dependencias web, creación de `FunctionsView.svelte` y maquetado de UI de doble panel.
*   **Hito 3: La Venalización del Intellisense.** Importación de la librería _Monaco Editor_, enlazado bidireccional de datos e interceptación cruzada de Typescript para los tipos nativos.

> [!TIP]
> Empezar obligatoriamente por el **Hito 1** es primordial. Probar las APIs de edición a través de utilidades como `curl` en terminal garantiza un cimiento sólido e irrompible antes de enfrentar integraciones web impredecibles del ecosistema de Frontend NPM.
