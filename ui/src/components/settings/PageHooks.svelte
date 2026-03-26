<script>
    import { onMount, tick } from "svelte";
    import ApiClient from "@/utils/ApiClient";
    import CommonHelper from "@/utils/CommonHelper";
    import tooltip from "@/actions/tooltip";
    import { pageTitle } from "@/stores/app";
    import { addErrorToast, addSuccessToast } from "@/stores/toasts";
    import PageWrapper from "@/components/base/PageWrapper.svelte";
    import Searchbar from "@/components/base/Searchbar.svelte";
    import RefreshButton from "@/components/base/RefreshButton.svelte";
    import SettingsSidebar from "@/components/settings/SettingsSidebar.svelte";
    import HooksEditor from "@/components/settings/HooksEditor.svelte";
    import HooksApiPreview from "@/components/settings/HooksApiPreview.svelte";

    $pageTitle = "Edge Functions";

    let hooks = [];
    let isLoading = false;
    let filter = "";
    let selectedHook = { name: "", content: "" };
    let editorPanel;
    let apiPreviewPanel;

    $: filteredHooks = hooks.filter((hook) => {
        if (!filter) return true;
        return hook.name.toLowerCase().includes(filter.toLowerCase());
    });

    onMount(() => {
        loadHooks();
    });

    async function loadHooks() {
        isLoading = true;
        try {
            hooks = await ApiClient.send("/api/hooks", {
                method: "GET",
            });
        } catch (err) {
            ApiClient.error(err);
        }
        isLoading = false;
    }

    function createNewHook() {
        selectedHook = {
            name: "",
            content: `/// <reference path="../pb_data/types.d.ts" />

// New Hook
routerAdd("GET", "/api/custom/hello", (e) => {
    return e.json(200, {
        message: "Hello from custom hook!",
        timestamp: new Date().toISOString()
    });
});

console.log('Hook loaded successfully!');
`,
        };
        editorPanel?.show();
    }

    async function editHook(hook) {
        isLoading = true;
        try {
            const response = await ApiClient.send(`/api/hooks/${hook.name}`, {
                method: "GET",
            });
            console.log("API response for", hook.name, ":", response);
            selectedHook = response;
            // Wait for Svelte to update the component with new selectedHook
            await tick();
            editorPanel?.show();
        } catch (err) {
            ApiClient.error(err);
        }
        isLoading = false;
    }

    async function deleteHook(hook) {
        const displayName = getDisplayName(hook.name);
        if (!confirm(`Are you sure you want to delete "${displayName}"?`)) {
            return;
        }

        isLoading = true;
        try {
            await ApiClient.send(`/api/hooks/${hook.name}`, {
                method: "DELETE",
            });
            addSuccessToast(`Function "${displayName}" deleted successfully`);
            await loadHooks();
        } catch (err) {
            ApiClient.error(err);
        }
        isLoading = false;
    }

    function closeEditor() {
        selectedHook = { name: "", content: "" };
        loadHooks();
    }

    function getDisplayName(hookName) {
        return hookName.endsWith(".pb.js") ? hookName.slice(0, -6) : hookName;
    }

    function formatModifiedDate(modified) {
        if (!modified) return "";
        try {
            return CommonHelper.formatToLocalDate(modified, "yyyy-MM-dd HH:mm");
        } catch (e) {
            return "";
        }
    }
</script>

<SettingsSidebar />

<PageWrapper>
    <header class="page-header">
        <nav class="breadcrumbs">
            <div class="breadcrumb-item">Settings</div>
            <div class="breadcrumb-item">{$pageTitle}</div>
        </nav>

        <RefreshButton on:refresh={loadHooks} />
    </header>

    <div class="wrapper">
        <div class="panel">
            <div class="panel-header hooks-header">
                <div class="panel-title">
                    <h4>Edge Functions</h4>
                    <span class="txt-hint">({filteredHooks.length})</span>
                </div>

                <div class="search-wrapper">
                    <Searchbar
                        value={filter}
                        placeholder="Search hooks..."
                        on:input={(e) => (filter = e.detail)}
                    />
                </div>

                <button type="button" class="btn btn-outline" on:click={() => apiPreviewPanel?.show()}>
                    <i class="ri-code-s-slash-line" />
                    <span class="txt">API Preview</span>
                </button>

                <button type="button" class="btn btn-expanded" on:click={createNewHook}>
                    <i class="ri-add-line" />
                    <span class="txt">New Function</span>
                </button>
            </div>

            <div class="panel-content">
                {#if isLoading}
                    <div class="loader" />
                {:else if filteredHooks.length}
                    <div class="list list-compact">
                        <div class="list-content">
                            {#each filteredHooks as hook (hook.name)}
                                <div class="list-item">
                                    <i class="ri-file-code-line" />
                                    <div class="content">
                                        <span class="txt">{getDisplayName(hook.name)}</span>
                                    </div>
                                    <span class="txt-hint txt-nowrap m-r-xs">
                                        {CommonHelper.formattedFileSize(hook.size)}
                                    </span>
                                    {#if formatModifiedDate(hook.modified)}
                                        <span class="txt-hint txt-nowrap m-r-xs">
                                            {formatModifiedDate(hook.modified)}
                                        </span>
                                    {/if}
                                    <div class="actions">
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-secondary"
                                            on:click={() => editHook(hook)}
                                        >
                                            <i class="ri-edit-line" />
                                            <span class="txt">Edit</span>
                                        </button>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-circle btn-secondary btn-danger"
                                            aria-label="Delete"
                                            use:tooltip={"Delete"}
                                            on:click={() => deleteHook(hook)}
                                        >
                                            <i class="ri-delete-bin-line" />
                                        </button>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    </div>
                {:else}
                    <div class="placeholder-section">
                        <div class="icon">
                            <i class="ri-file-code-line" />
                        </div>
                        <h4>No edge functions found</h4>
                        <p class="txt-hint">
                            Create your first edge function to add custom server-side logic.
                        </p>
                        <button type="button" class="btn btn-expanded" on:click={createNewHook}>
                            <i class="ri-add-line" />
                            <span class="txt">New Function</span>
                        </button>
                    </div>
                {/if}
            </div>
        </div>
    </div>
</PageWrapper>

<HooksEditor bind:this={editorPanel} hook={selectedHook} on:close={closeEditor} />

<HooksApiPreview bind:this={apiPreviewPanel} />

<style>
    .hooks-header {
        display: flex;
        align-items: center;
        gap: var(--smSpacing);
    }

    .search-wrapper {
        flex: 1;
        min-width: 0;
    }

    .search-wrapper :global(.searchbar) {
        width: 100%;
    }

    .placeholder-section {
        text-align: center;
        padding: var(--xlSpacing);
    }

    .placeholder-section .icon {
        font-size: 4rem;
        opacity: 0.3;
        margin-bottom: var(--baseSpacing);
    }

    .placeholder-section h4 {
        margin-bottom: var(--xsSpacing);
    }

    .placeholder-section p {
        margin-bottom: var(--baseSpacing);
    }
</style>
