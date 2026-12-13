<script>
  import Header from '../Header.svelte';
  import { api } from '../api.js';
  import { STATUS_META, formatDate, formatTime } from '../format.js';

  let { siteId } = $props();

  let site = $state(null);
  let history = $state([]);
  let error = $state('');
  let loading = $state(true);
  let retryingId = $state(null);
  let scroller = $state(null);
  let dragging = $state(false);
  let startX = 0;
  let scrollLeftStart = 0;
  let moved = false;

  function onPointerDown(event) {
    moved = false;
    if (event.button !== 0 || event.target.closest('a, button')) return;
    dragging = true;
    startX = event.clientX;
    scrollLeftStart = scroller.scrollLeft;
    scroller.setPointerCapture(event.pointerId);
  }

  function onPointerMove(event) {
    if (!dragging) return;
    const dx = event.clientX - startX;
    if (Math.abs(dx) > 4) moved = true;
    scroller.scrollLeft = scrollLeftStart - dx;
  }

  function onPointerUp(event) {
    if (!dragging) return;
    dragging = false;
    if (scroller.hasPointerCapture(event.pointerId)) {
      scroller.releasePointerCapture(event.pointerId);
    }
  }

  async function loadHistory({ silent = false } = {}) {
    try {
      const data = await api.getSiteHistory(siteId);
      site = data.site;
      history = data.history;
    } catch (err) {
      if (!silent) error = err.message;
    } finally {
      loading = false;
    }
  }

  async function retry(changeId) {
    error = '';
    retryingId = changeId;
    try {
      const updated = await api.retryChange(changeId);
      history = history.map((item) => (item.id === changeId ? updated.change : item));
    } catch (err) {
      error = err.message;
    } finally {
      retryingId = null;
    }
  }

  loadHistory();

  $effect(() => {
    const hasActiveAnalysis = history.some(
      (item) => item.status === 'pending' || item.status === 'processing',
    );
    if (!hasActiveAnalysis) return;
    const timer = setInterval(() => loadHistory({ silent: true }), 5000);
    return () => clearInterval(timer);
  });
</script>

<Header>
  <a href={`#/sites/${siteId}/settings`} class="btn btn-secondary">Ayarlar</a>
  <a href="#/sites" class="btn btn-secondary">Listeye dön</a>
</Header>

<main class="mx-auto max-w-5xl space-y-8 px-6 py-10">
  {#if loading}
    <p class="text-sm text-g900">Yükleniyor…</p>
  {:else if error && !site}
    <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
  {:else if site}
    <div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h1 class="text-3xl font-semibold tracking-tight">{site.name}</h1>
        <a href={site.url} target="_blank" rel="noreferrer" class="mt-1.5 inline-block text-sm text-g900 hover:underline">
          {site.url}
        </a>
      </div>
      <span class="inline-flex w-fit items-center rounded-full border border-g400 px-3 py-1 text-xs text-g900">
        {history.length} değişiklik
      </span>
    </div>

    {#if error}
      <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
    {/if}

    {#if history.length === 0}
      <div class="card p-8 text-center text-sm text-g900">
        Henüz değişiklik tespit edilmedi. Sistem siteyi belirlenen aralıkla kontrol ediyor.
      </div>
    {:else}
      <div
        role="region"
        aria-label="Zaman çizelgesi"
        bind:this={scroller}
        onpointerdown={onPointerDown}
        onpointermove={onPointerMove}
        onpointerup={onPointerUp}
        onpointercancel={onPointerUp}
        onclickcapture={(e) => moved && e.preventDefault()}
        class="card no-scrollbar select-none overflow-x-auto p-6 sm:p-8 {dragging ? 'cursor-grabbing' : 'cursor-grab'}"
      >
        <ol class="flex min-w-max items-start">
          {#each history as item, index (item.id)}
            {@const status = STATUS_META[item.status] ?? { label: item.status, dot: 'bg-fg', text: 'text-g900' }}
            <li class="relative w-64 shrink-0 pr-8 last:w-56 last:pr-0">
              <div class="relative flex h-6 items-center">
                {#if index < history.length - 1}
                  <span class="absolute left-3 right-0 top-1/2 h-px -translate-y-1/2 bg-g400"></span>
                {/if}
                <span class="relative z-10 block size-3 rounded-full ring-4 ring-bg {status.dot}"></span>
              </div>

              <div class="mt-4 space-y-2">
                <div class="flex items-center gap-2 text-xs text-g900">
                  <time datetime={item.created_at}>{formatDate(item.created_at)}</time>
                  <span aria-hidden="true">·</span>
                  <span>{formatTime(item.created_at)}</span>
                </div>

                <p class="text-xs font-medium {status.text}">{status.label}</p>

                {#if item.summary?.summary}
                  <p class="line-clamp-3 text-sm leading-relaxed text-fg">{item.summary.summary}</p>
                {:else if item.diff}
                  <p class="line-clamp-2 font-mono text-xs text-g900">{item.diff}</p>
                {/if}

                <div class="flex items-center gap-3 pt-1 text-xs">
                  <a href={`#/changes/${item.id}`} class="font-medium hover:underline">Detay →</a>
                  {#if item.status === 'failed'}
                    <button
                      type="button"
                      class="font-medium text-danger hover:underline disabled:opacity-50"
                      disabled={retryingId === item.id}
                      onclick={() => retry(item.id)}
                    >
                      {retryingId === item.id ? 'Tekrar deneniyor…' : 'Tekrar dene'}
                    </button>
                  {/if}
                </div>
              </div>
            </li>
          {/each}
        </ol>
      </div>
    {/if}
  {/if}
</main>
