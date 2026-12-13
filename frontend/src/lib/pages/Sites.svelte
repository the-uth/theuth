<script>
  import Header from '../Header.svelte';
  import { api } from '../api.js';
  import { formatDateTime } from '../format.js';

  let sites = $state([]);
  let query = $state('');
  let error = $state('');
  let loading = $state(true);

  const filteredSites = $derived.by(() => {
    const term = query.trim().toLowerCase();
    if (!term) return sites;
    return sites.filter(
      (site) => site.name.toLowerCase().includes(term) || site.url.toLowerCase().includes(term),
    );
  });

  async function loadSites() {
    try {
      sites = await api.listSites();
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  loadSites();
</script>

<Header />

<main class="mx-auto max-w-5xl space-y-6 px-6 py-10">
  <div>
    <h1 class="text-3xl font-semibold tracking-tight">İzlenen siteler</h1>
    <p class="mt-1 text-g900">Arşive eklenmiş web sitelerini ve durumlarını görüntüleyin.</p>
  </div>

  <div class="flex items-center gap-2">
    <input class="input" type="search" placeholder="Site adı veya adres ara…" bind:value={query} />
    <a
      href="#/add-site"
      class="btn btn-primary w-10 shrink-0 px-0 text-lg leading-none"
      aria-label="Website Ekle"
      title="Website Ekle"
    >+</a>
  </div>

  {#if loading}
    <p class="text-sm text-g900">Yükleniyor…</p>
  {:else if error}
    <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
  {:else if filteredSites.length === 0}
    <p class="text-sm text-g900">{query ? 'Aramanızla eşleşen site yok.' : 'Henüz site eklenmemiş.'}</p>
  {:else}
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each filteredSites as site (site.id)}
        <li class="card flex flex-col justify-between p-5">
          <div>
            <div class="flex items-start justify-between gap-2">
              <h2 class="font-medium">{site.name}</h2>
              <span class="shrink-0 rounded-full border border-g400 px-2 py-0.5 text-xs {site.is_active ? 'text-ok' : 'text-g900'}">
                {site.is_active ? 'Aktif' : 'Duraklatıldı'}
              </span>
            </div>
            <a href={site.url} target="_blank" rel="noreferrer" class="mt-1 block truncate text-sm text-g900 hover:underline">
              {site.url}
            </a>
            <p class="mt-3 text-xs text-g900">
              Her {site.check_interval} dk · {formatDateTime(site.last_checked_at)}
            </p>
          </div>
          <div class="mt-4 flex items-center justify-between border-t border-g400 pt-3 text-sm">
            <a href={`#/timeline/${site.id}`} class="font-medium hover:underline">Zaman çizelgesi →</a>
            <a href={`#/sites/${site.id}/settings`} class="text-g900 hover:text-fg hover:underline">Ayarlar</a>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</main>
