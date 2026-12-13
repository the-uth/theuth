<script>
  import Header from '../Header.svelte';
  import { api } from '../api.js';
  import { DETAIL_TYPE_LABELS, STATUS_META, formatDateTime } from '../format.js';

  let { changeId } = $props();

  let site = $state(null);
  let change = $state(null);
  let error = $state('');
  let loading = $state(true);
  let retrying = $state(false);

  async function loadChange() {
    try {
      const data = await api.getChange(changeId);
      site = data.site;
      change = data.change;
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  async function handleRetry() {
    error = '';
    retrying = true;
    try {
      const data = await api.retryChange(changeId);
      site = data.site;
      change = data.change;
    } catch (err) {
      error = err.message;
    } finally {
      retrying = false;
    }
  }

  loadChange();
</script>

<Header>
  {#if site}
    <a href={`#/timeline/${site.id}`} class="btn btn-secondary">Zaman çizelgesi</a>
  {/if}
  <a href="#/sites" class="btn btn-secondary">Listeye dön</a>
</Header>

<main class="mx-auto max-w-3xl space-y-6 px-6 py-10">
  {#if loading}
    <p class="text-sm text-g900">Yükleniyor…</p>
  {:else if error && !change}
    <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
  {:else if site && change}
    {@const status = STATUS_META[change.status] ?? { label: change.status, text: 'text-g900' }}

    <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h1 class="text-3xl font-semibold tracking-tight">{site.name}</h1>
        <a href={site.url} target="_blank" rel="noreferrer" class="mt-1 inline-block text-sm text-g900 hover:underline">
          {site.url}
        </a>
      </div>
      <div class="flex items-center gap-3">
        <span class="rounded-full border border-g400 px-3 py-1 text-xs font-medium {status.text}">
          {status.label}
        </span>
        {#if change.status === 'failed'}
          <button class="btn btn-primary" disabled={retrying} onclick={handleRetry}>
            {retrying ? 'Tekrar deneniyor…' : 'Analizi tekrar dene'}
          </button>
        {/if}
      </div>
    </div>

    {#if error}
      <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
    {/if}

    <div class="card space-y-4 p-6">
      <div class="flex items-center justify-between text-xs text-g900">
        <span>Değişiklik #{change.id}</span>
        <time datetime={change.created_at}>{formatDateTime(change.created_at)}</time>
      </div>

      {#if change.summary}
        <div class="space-y-3">
          <h2 class="font-medium">Yapay Zeka Özeti</h2>
          <p class="text-sm leading-relaxed text-fg">{change.summary.summary}</p>
          {#if change.summary.details?.length}
            <ul class="space-y-2 border-t border-g400 pt-3">
              {#each change.summary.details as detail}
                <li class="flex items-start gap-2.5 text-sm">
                  <span class="mt-0.5 shrink-0 rounded border border-g400 px-1.5 py-0.5 text-xs text-g900">
                    {DETAIL_TYPE_LABELS[detail.type] ?? detail.type}
                  </span>
                  <span class="text-g900">{detail.description}</span>
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      {:else}
        <p class="text-sm text-g900">
          {change.status === 'failed'
            ? 'Analiz başarısız oldu. Yukarıdaki butonla tekrar deneyebilirsiniz.'
            : 'Yapay zeka özeti henüz hazır değil.'}
        </p>
      {/if}
    </div>

    {#if change.diff}
      <div class="card space-y-2 p-6">
        <h2 class="font-medium">Ham Fark (Diff)</h2>
        <pre class="overflow-x-auto whitespace-pre-wrap rounded-md border border-g400 bg-g100 p-4 font-mono text-xs">{change.diff}</pre>
      </div>
    {/if}
  {/if}
</main>
