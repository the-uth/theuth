<script>
  import Header from '../Header.svelte';

  const features = [
    ['Ortak Hafızaya Katkıda Bulunun', 'Siz de kaybolmasını istemediğiniz sayfaları ekleyerek bu ortak geçmişi korumamıza katkıda bulunabilirsiniz.'],
    ['İnternetin Hafızası Silinmesin', 'Web siteleri değişir, geride kalan içerikler çoğu zaman unutulur gider. Biz, internetin geçmişini bugüne taşımak için buradayız.'],
    ['Otomatik Geçmiş Oluşturma', 'Eklediğiniz web siteleri sistem tarafından düzenli olarak izlenir; zaman ilerledikçe sayfanın tüm değişimleri kaydedilerek geçmişi oluşturulur.'],
  ];
</script>

<div class="flex min-h-screen flex-col">
  <Header />

  <main class="mx-auto w-full max-w-5xl flex-1 px-6">
    <section class="py-24 text-center">
      <span class="inline-block rounded-full border border-g400 px-3 py-1 text-xs text-g900">
        Otomatik Web Arşivi
      </span>
      <h1 class="mx-auto mt-6 max-w-2xl text-5xl font-semibold tracking-tighter sm:text-6xl">
        Web sitelerini izleyin, geçmişini oluşturun
      </h1>
      <p class="mx-auto mt-5 max-w-xl text-g900">
        Takip etmek istediğiniz web adreslerini ekleyin; sistemimiz zaman ilerledikçe sitelerdeki tüm değişimleri düzenli olarak kaydedip arşivlesin.
      </p>
      <div class="mt-8 flex justify-center">
        <a href="#/sites" class="btn btn-primary h-11 px-6">Yolculuğa Başla</a>
      </div>
    </section>

    <section class="grid gap-4 pb-16 sm:grid-cols-3">
      {#each features as [title, text]}
        <div class="card p-6">
          <h3 class="font-medium">{title}</h3>
          <p class="mt-2 text-sm text-g900">{text}</p>
        </div>
      {/each}
    </section>
  </main>

  <footer class="py-6 text-center text-xs text-g900">
    © 2026 <a href="https://github.com/the-uth" target="_blank" rel="noreferrer" class="font-medium text-fg hover:underline">theuth</a>
  </footer>
</div>
