<script>
    import { createEventDispatcher, onDestroy, onMount, tick } from "svelte";
    import { keymap, highlightSpecialChars, drawSelection, dropCursor, rectangularSelection, highlightActiveLineGutter, EditorView } from "@codemirror/view";
    import { EditorState } from "@codemirror/state";
    import { defaultHighlightStyle, syntaxHighlighting, bracketMatching } from "@codemirror/language";
    import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
    import { searchKeymap, highlightSelectionMatches } from "@codemirror/search";
    import { autocompletion, completionKeymap, closeBrackets, closeBracketsKeymap } from "@codemirror/autocomplete";
    import { javascript as javascriptLang } from "@codemirror/lang-javascript";
    import ApiClient from "@/utils/ApiClient";
    import { addErrorToast, addSuccessToast } from "@/stores/toasts";
    import OverlayPanel from "@/components/base/OverlayPanel.svelte";

    export let hook = { name: "", content: "" };

    const dispatch = createEventDispatcher();

    let panel;
    let editorContainer;
    let editorView;
    let isSaving = false;
    let name = "";
    let content = "";

    $: isNewHook = !hook.name;

    export function show() {
        
        
        // Remove .pb.js extension for display
        let displayName = hook.name || "";
        if (displayName.endsWith(".pb.js")) {
            displayName = displayName.slice(0, -6);
        }
        name = displayName;
        content = hook.content || "";
        
        panel?.show();
    }

    export function hide() {
        if (editorView) {
            editorView.destroy();
            editorView = null;
        }
        return panel?.hide();
    }

    async function onPanelShow() {
        
        
        await tick();
        
        
        
        // Dispose old editor if exists
        if (editorView) {
            
            editorView.destroy();
            editorView = null;
        }
        
        // Create CodeMirror editor
        createEditor();
    }

    onDestroy(() => {
        if (editorView) {
            editorView.destroy();
        }
    });

    function createEditor() {
       
        
        if (!editorContainer) {
            console.error("Editor container not found");
            return;
        }

        editorView = new EditorView({
            parent: editorContainer,
            state: EditorState.create({
                doc: content || "",
                extensions: [
                    highlightActiveLineGutter(),
                    highlightSpecialChars(),
                    history(),
                    drawSelection(),
                    dropCursor(),
                    EditorState.allowMultipleSelections.of(true),
                    syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
                    bracketMatching(),
                    closeBrackets(),
                    rectangularSelection(),
                    highlightSelectionMatches(),
                    keymap.of([
                        ...closeBracketsKeymap,
                        ...defaultKeymap,
                        searchKeymap.find((item) => item.key === "Mod-d"),
                        ...historyKeymap,
                        ...completionKeymap,
                    ]),
                    EditorView.lineWrapping,
                    autocompletion({
                        icons: false,
                    }),
                    javascriptLang(),
                    EditorView.updateListener.of((update) => {
                        if (update.docChanged) {
                            content = update.state.doc.toString();
                        }
                    }),
                ],
            }),
        });

        
    }

    async function save() {
        if (!name.trim()) {
            addErrorToast("Function name is required");
            return;
        }

        // Automatically add .pb.js extension
        const fullName = name.endsWith(".pb.js") ? name : name + ".pb.js";

        isSaving = true;
        try {
            const method = isNewHook ? "POST" : "PATCH";
            const url = isNewHook ? "/api/hooks" : `/api/hooks/${hook.name}`;

            await ApiClient.send(url, {
                method,
                body: JSON.stringify({
                    name: isNewHook ? fullName : undefined,
                    content,
                }),
            });

            addSuccessToast(`Function "${name}" saved successfully`);
            hide();
            dispatch("close");
        } catch (err) {
            ApiClient.error(err);
        }
        isSaving = false;
    }

    function close() {
        hide();
        dispatch("close");
    }
</script>

<OverlayPanel
    bind:this={panel}
    popup
    class="overlay-panel-xxl hooks-editor-panel"
    on:show={onPanelShow}
    on:hide
>
    <svelte:fragment slot="header">
        <h4>{isNewHook ? "New" : "Edit"} Edge Function</h4>
    </svelte:fragment>

    <div class="editor-wrapper">
        {#if isNewHook}
            <div class="form-field">
                <label for="hook_name">Function name</label>
                <input
                    type="text"
                    id="hook_name"
                    bind:value={name}
                    placeholder="my_function"
                />
                <div class="help-block">
                    <p>The .pb.js extension will be added automatically.</p>
                </div>
            </div>
        {/if}

        <div class="editor-container" bind:this={editorContainer}>
        </div>
    </div>

    <svelte:fragment slot="footer">
        <button type="button" class="btn btn-transparent" on:click={close} disabled={isSaving}>
            <span class="txt">Cancel</span>
        </button>
        <button type="button" class="btn btn-expanded" on:click={save} disabled={isSaving}>
            {#if isSaving}
                <span class="loader loader-sm" />
            {:else}
                <i class="ri-save-line" />
            {/if}
            <span class="txt">Save</span>
        </button>
    </svelte:fragment>
</OverlayPanel>

<style>
    .editor-wrapper {
        display: flex;
        flex-direction: column;
        height: 100%;
        gap: var(--baseSpacing);
    }

    .editor-container {
        flex: 1;
        min-height: 500px;
        width: 100%;
        border: 1px solid var(--baseAlt2Color);
        border-radius: var(--baseRadius);
        overflow: hidden;
        position: relative;
        background: var(--baseColor);
    }

    .editor-container :global(.cm-editor) {
        height: 100%;
    }

    .editor-container :global(.cm-scroller) {
        overflow: auto;
    }

    :global(.hooks-editor-panel .overlay-panel-content) {
        display: flex;
        flex-direction: column;
        min-height: 600px;
    }

    :global(.hooks-editor-panel) {
        max-width: 90vw !important;
        width: 1400px !important;
    }
</style>
