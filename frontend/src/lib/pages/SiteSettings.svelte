<script>
  import Header from '../Header.svelte';
  import { api } from '../api.js';
  import { navigate } from '../router.svelte.js';

  let { siteId } = $props();

  let name = $state('');
  let url = $state('');
  let checkInterval = $state(5);
  let isActive = $state(true);

  let loading = $state(true);
  let saving = $state(false);
  let deleting = $state(false);
  let error = $state('');
  let saved = $state(false);

  async function loadSite() {
    try {
      const site = await api.getSite(siteId);
      name = site.name;
      url = site.url;
      checkInterval = site.check_interval;
      isActive = site.is_active;
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  async function handleSave(event) {
    event.preventDefault();
    error = '';
    saved = false;
    saving = true;
    try {
      const updated = await api.updateSite(siteId, {
        name: name.trim(),
        url: url.trim(),
        check_interval: Number(checkInterval),
        is_active: isActive,
      });
      name = updated.name;
      url = updated.url;
      checkInterval = updated.check_interval;
      isActive = updated.is_active;
      saved = true;
    } catch (err) {
      error = err.message;
    } finally {
      saving = false;
    }
  }

  async function handleDelete() {
    if (!confirm('Bu siteyi ve tüm geçmiş kayıtlarını silmek istediğinize emin misiniz?')) return;
    error = '';
    deleting = true;
    try {
      await api.deleteSite(siteId);
      navigate('/sites');
    } catch (err) {
      error = err.message;
      deleting = false;
    }
  }

  loadSite();
</script>

<Header>
  <a href={`#/timeline/${siteId}`} class="btn btn-secondary">Zaman çizelgesi</a>
  <a href="#/sites" class="btn btn-secondary">Listeye dön</a>
</Header>

<div class="grid min-h-[calc(100vh-4rem)] place-items-center px-4 py-10">
  <div class="w-full max-w-sm space-y-4">
    {#if loading}
      <p class="text-center text-sm text-g900">Yükleniyor…</p>
    {:else}
      <form onsubmit={handleSave} class="card space-y-4 p-6">
        <div>
          <h1 class="text-xl font-semibold tracking-tight">Site ayarları</h1>
          <p class="mt-1 text-sm text-g900">İzleme sıklığını ve site bilgilerini güncelleyin.</p>
        </div>

        {#if error}
          <p class="rounded-md border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">{error}</p>
        {/if}
        {#if saved}
          <p class="rounded-md border border-ok/40 bg-ok/10 px-3 py-2 text-sm text-ok">Ayarlar kaydedildi.</p>
        {/if}

        <label class="block space-y-1.5 text-sm font-medium">
          Site adı
          <input class="input" required bind:value={name} />
        </label>
        <label class="block space-y-1.5 text-sm font-medium">
          Adres (URL)
          <input class="input" type="url" required bind:value={url} />
        </label>
        <label class="block space-y-1.5 text-sm font-medium">
          Kontrol aralığı (dakika)
          <input class="input" type="number" min="1" max="10080" required bind:value={checkInterval} />
        </label>
        <label class="flex items-center gap-2 text-sm font-medium">
          <input type="checkbox" class="size-4 accent-fg" bind:checked={isActive} />
          İzleme aktif
        </label>

        <button class="btn btn-primary w-full" disabled={saving || deleting}>
          {saving ? 'Kaydediliyor…' : 'Değişiklikleri kaydet'}
        </button>
      </form>

      <div class="card flex items-center justify-between p-4">
        <span class="text-sm text-g900">Siteyi ve tüm geçmişini sil</span>
        <button
          type="button"
          class="btn border border-danger/40 text-danger hover:bg-danger/10"
          disabled={saving || deleting}
          onclick={handleDelete}
        >
          {deleting ? 'Siliniyor…' : 'Sil'}
        </button>
      </div>
    {/if}
  </div>
</div>
