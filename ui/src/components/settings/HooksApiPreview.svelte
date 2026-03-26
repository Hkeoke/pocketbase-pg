<script>
    import OverlayPanel from "@/components/base/OverlayPanel.svelte";
    import CodeBlock from "@/components/base/CodeBlock.svelte";

    let panel;

    export function show() {
        return panel?.show();
    }

    export function hide() {
        return panel?.hide();
    }

    const customRouteExample = `/// <reference path="../pb_data/types.d.ts" />

// Custom API route
routerAdd("GET", "/api/custom/hello", (e) => {
    return e.json(200, {
        message: "Hello World!",
        timestamp: new Date().toISOString()
    });
});

// Route with parameters
routerAdd("GET", "/api/custom/users/{id}", (e) => {
    const userId = e.request.pathValue("id");
    
    // Use $app methods directly (NOT $app.dao())
    const user = $app.findRecordById("users", userId);
    
    return e.json(200, {
        id: user.id,
        username: user.get("username"),
        email: user.get("email")
    });
});

// POST route with body
routerAdd("POST", "/api/custom/process", (e) => {
    const body = e.requestInfo().body;
    
    // Process data...
    
    return e.json(200, { success: true });
});`;

    const eventHooksExample = `/// <reference path="../pb_data/types.d.ts" />

// Before record create
onRecordCreate((e) => {
    console.log("Creating record:", e.record.id);
    
    // Modify record before saving
    e.record.set("status", "pending");
    
    e.next();
}, "posts");

// After record create success
onRecordAfterCreateSuccess((e) => {
    console.log("Record created:", e.record.id);
    
    // Send notification, update cache, etc.
    
    e.next();
}, "posts");

// Before record update
onRecordUpdate((e) => {
    console.log("Updating record:", e.record.id);
    
    // Validate changes
    if (e.record.get("price") < 0) {
        throw new BadRequestError("Price cannot be negative");
    }
    
    e.next();
}, "products");

// After record delete success
onRecordAfterDeleteSuccess((e) => {
    console.log("Record deleted:", e.record.id);
    
    // Cleanup related data
    
    e.next();
}, "posts");

// Auth hooks
onRecordAuthRequest((e) => {
    console.log("Auth request for:", e.record.get("email"));
    
    e.next();
}, "users");

onRecordAuthRefreshRequest((e) => {
    console.log("Token refresh for:", e.record.id);
    
    e.next();
}, "users");`;

    const databaseExample = `/// <reference path="../pb_data/types.d.ts" />

routerAdd("GET", "/api/custom/stats", (e) => {
    // Get all records using $app methods (NOT $app.dao())
    const allPosts = $app.findRecordsByFilter(
        "posts",
        "", // empty filter = all records
        "-created", // sort by created desc
        100, // limit
        0 // offset
    );
    
    // Filter records
    const publishedPosts = $app.findRecordsByFilter(
        "posts",
        "status = 'published'",
        "-created",
        50,
        0
    );
    
    // Get single record
    const post = $app.findRecordById("posts", "RECORD_ID");
    
    // Get first matching record
    const firstPost = $app.findFirstRecordByFilter(
        "posts",
        "status = 'published'"
    );
    
    return e.json(200, {
        total: allPosts.length,
        published: publishedPosts.length,
        firstPost: {
            id: firstPost.id,
            title: firstPost.get("title")
        }
    });
});`;

    const middlewareExample = `/// <reference path="../pb_data/types.d.ts" />

// Add CORS middleware
routerUse((next) => {
    return (e) => {
        e.response.header().set("Access-Control-Allow-Origin", "*");
        e.response.header().set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE");
        e.response.header().set("Access-Control-Allow-Headers", "Content-Type");
        
        return next(e);
    };
});

// Authentication middleware
routerUse((next) => {
    return (e) => {
        const token = e.request.header().get("Authorization");
        
        if (!token) {
            return e.json(401, { error: "Unauthorized" });
        }
        
        // Verify token...
        
        return next(e);
    };
});`;

    const utilsExample = `/// <reference path="../pb_data/types.d.ts" />

routerAdd("GET", "/api/custom/utils", (e) => {
    // Get app settings
    const settings = $app.settings();
    const appName = settings.meta.appName;
    
    // Get query parameters
    const page = e.request.url.query().get("page") || "1";
    const search = e.request.url.query().get("search");
    
    // Get request headers
    const userAgent = e.request.header.get("User-Agent");
    const contentType = e.request.header.get("Content-Type");
    
    // Get request body
    const body = e.requestInfo().body;
    
    // Set response headers
    e.response.header().set("X-Custom-Header", "value");
    
    // Return different status codes
    return e.json(200, { success: true });
    // return e.json(400, { error: "Bad request" });
    // return e.json(404, { error: "Not found" });
    // return e.json(500, { error: "Server error" });
    
    // Return HTML
    // return e.html(200, "<h1>Hello</h1>");
    
    // Return no content
    // return e.noContent(204);
    
    // Redirect
    // return e.redirect(302, "/other-page");
});`;
</script>

<OverlayPanel bind:this={panel} class="overlay-panel-xl hooks-api-preview-panel" on:hide on:show>
    <svelte:fragment slot="header">
        <h4>Edge Functions API Documentation</h4>
    </svelte:fragment>

    <div class="docs-wrapper">
        <div class="section">
            <h5>1. Custom API Routes</h5>
            <p class="txt-hint m-b-sm">
                Create custom HTTP endpoints that can be called from your frontend or external services.
            </p>
            <CodeBlock language="javascript" content={customRouteExample} />
        </div>

        <div class="section m-t-base">
            <h5>2. Event Hooks</h5>
            <p class="txt-hint m-b-sm">
                React to database events like record creation, updates, and deletions.
            </p>
            <CodeBlock language="javascript" content={eventHooksExample} />
        </div>

        <div class="section m-t-base">
            <h5>3. Database Operations</h5>
            <p class="txt-hint m-b-sm">
                Access and manipulate your database directly using the DAO (Data Access Object).
            </p>
            <CodeBlock language="javascript" content={databaseExample} />
        </div>

        <div class="section m-t-base">
            <h5>4. Middleware</h5>
            <p class="txt-hint m-b-sm">
                Add middleware to process requests before they reach your routes.
            </p>
            <CodeBlock language="javascript" content={middlewareExample} />
        </div>

        <div class="section m-t-base">
            <h5>5. Request/Response Utilities</h5>
            <p class="txt-hint m-b-sm">
                Work with request data and send different types of responses.
            </p>
            <CodeBlock language="javascript" content={utilsExample} />
        </div>

        <div class="section m-t-base">
            <h5>Available Global Objects</h5>
            <div class="alert alert-info">
                <div class="content">
                    <p><strong>$app</strong> - Main application instance</p>
                    <ul>
                        <li><code>$app.findRecordById(collection, id)</code> - Find record by ID</li>
                        <li><code>$app.findRecordsByFilter(collection, filter, sort, limit, offset)</code> - Query records</li>
                        <li><code>$app.findFirstRecordByFilter(collection, filter)</code> - Find first matching record</li>
                        <li><code>$app.settings()</code> - Application settings</li>
                    </ul>
                    
                    <p class="m-t-sm"><strong>Route Functions</strong></p>
                    <ul>
                        <li><code>routerAdd(method, path, handler)</code> - Add custom routes</li>
                        <li><code>routerUse(middleware)</code> - Add middleware</li>
                    </ul>

                    <p class="m-t-sm"><strong>Event Hooks (Create)</strong></p>
                    <ul>
                        <li><code>onRecordCreate(handler, collection?)</code></li>
                        <li><code>onRecordAfterCreateSuccess(handler, collection?)</code></li>
                    </ul>

                    <p class="m-t-sm"><strong>Event Hooks (Update)</strong></p>
                    <ul>
                        <li><code>onRecordUpdate(handler, collection?)</code></li>
                        <li><code>onRecordAfterUpdateSuccess(handler, collection?)</code></li>
                    </ul>

                    <p class="m-t-sm"><strong>Event Hooks (Delete)</strong></p>
                    <ul>
                        <li><code>onRecordDelete(handler, collection?)</code></li>
                        <li><code>onRecordAfterDeleteSuccess(handler, collection?)</code></li>
                    </ul>

                    <p class="m-t-sm"><strong>Auth Hooks</strong></p>
                    <ul>
                        <li><code>onRecordAuthRequest(handler, collection?)</code></li>
                        <li><code>onRecordAuthRefreshRequest(handler, collection?)</code></li>
                    </ul>

                    <p class="m-t-sm"><strong>Request Object (e)</strong></p>
                    <ul>
                        <li><code>e.requestInfo().body</code> - Get request body</li>
                        <li><code>e.request.header.get(name)</code> - Get header</li>
                        <li><code>e.request.url.query().get(name)</code> - Get query param</li>
                        <li><code>e.request.pathValue(name)</code> - Get path parameter</li>
                    </ul>

                    <p class="m-t-sm"><strong>Response Methods</strong></p>
                    <ul>
                        <li><code>e.json(status, data)</code> - JSON response</li>
                        <li><code>e.html(status, html)</code> - HTML response</li>
                        <li><code>e.noContent(status)</code> - Empty response</li>
                        <li><code>e.redirect(status, url)</code> - Redirect</li>
                    </ul>
                </div>
            </div>
        </div>

        <div class="section m-t-base">
            <h5>Calling Your Custom Routes</h5>
            <div class="alert">
                <div class="content">
                    <p><strong>JavaScript/TypeScript:</strong></p>
                    <pre><code>const response = await fetch('http://127.0.0.1:8090/api/custom/your-route', {'{'} 
    method: 'GET',
    headers: {'{'} 'Content-Type': 'application/json' {'}'}
{'}'});
const data = await response.json();</code></pre>

                    <p class="m-t-sm"><strong>cURL:</strong></p>
                    <pre><code>curl -X GET http://127.0.0.1:8090/api/custom/your-route</code></pre>
                </div>
            </div>
        </div>
    </div>

    <svelte:fragment slot="footer">
        <button type="button" class="btn btn-transparent" on:click={() => hide()}>
            <span class="txt">Close</span>
        </button>
    </svelte:fragment>
</OverlayPanel>

<style>
    .docs-wrapper {
        padding: var(--baseSpacing);
    }

    .section h5 {
        margin-bottom: var(--smSpacing);
    }

    .section code {
        background: var(--baseAlt1Color);
        padding: 2px 6px;
        border-radius: 3px;
        font-family: monospace;
        font-size: 0.9em;
    }

    .section ul {
        list-style: disc;
        padding-left: var(--baseSpacing);
        margin-top: var(--xsSpacing);
    }

    .section ul li {
        margin-bottom: var(--xsSpacing);
    }

    .section pre {
        overflow-x: auto;
        white-space: pre;
        background: var(--baseAlt1Color);
        padding: var(--smSpacing);
        border-radius: var(--baseRadius);
        font-size: 0.9em;
    }

    .section pre code {
        background: transparent;
        padding: 0;
    }
</style>
