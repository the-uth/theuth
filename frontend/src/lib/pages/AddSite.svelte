<script>
  import Header from '../Header.svelte';
  import { api } from '../api.js';

  let name = $state('');
  let url = $state('');
  let checkInterval = $state(5);
  let error = $state('');
  let createdSite = $state(null);
  let loading = $state(false);

  async function handleSubmit(event) {
    event.preventDefault();
    error = '';
    createdSite = null;
    loading = true;
    try {
      createdSite = await api.createSite({
        name: name.trim(),
        url: url.trim(),
        check_interval: Number(checkInterval),
      });
      name = '';
      url = '';
      checkInterval = 5;
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<Header>
  <a href="#/sites" class="btn btn-secondary">Listeye dön</a>
</Header>

<div class="grid min-h-[calc(100vh-4rem)] place-items-center px-4">
  <div class="w-full max-w-sm">
    <form onsubmit={handleSubmit} class="card space-y-4 p-6">
      <div>
        <h1 class="text-xl font-semibold tracking-tight">Website ekle</h1>
        <p class="mt-1 text-sm text-g900">Arşivlenmesini istediğiniz sayfanın adresini girin.</p>
      </div>

      {#if error}
        <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
      {/if}
      {#if createdSite}
        <div class="rounded-md border border-ok/40 bg-ok/10 px-3 py-2 text-sm text-ok">
          <p>{createdSite.name} eklendi ve ilk kaydı alındı.</p>
          <a href={`#/timeline/${createdSite.id}`} class="mt-1 inline-block font-medium underline">Zaman çizelgesini aç →</a>
        </div>
      {/if}

      <label class="block space-y-1.5 text-sm font-medium">
        Site adı
        <input class="input" required placeholder="Örnek Site" bind:value={name} />
      </label>
      <label class="block space-y-1.5 text-sm font-medium">
        Adres (URL)
        <input class="input" type="url" required placeholder="https://ornek.com" bind:value={url} />
      </label>
      <label class="block space-y-1.5 text-sm font-medium">
        Kontrol aralığı (dakika)
        <input class="input" type="number" min="1" max="10080" required bind:value={checkInterval} />
      </label>

      <button class="btn btn-primary w-full" disabled={loading}>
        {loading ? 'Ekleniyor…' : 'Siteyi ekle'}
      </button>
    </form>
  </div>
</div>
