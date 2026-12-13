# THEUTH 

THEUTH, belirlenen web sitelerindeki içerik değişikliklerini izleyen bir Go REST API projesidir. Uygulama siteleri belirli aralıklarla kontrol eder, önceki ve yeni HTML metni arasındaki farkı oluşturur ve değişiklikleri Google Gemini API ile Türkçe olarak özetler.

## Özellikler

- HTTP/HTTPS web siteleri ekleme, listeleme, güncelleme ve silme
- Siteleri dakikalık olarak kontrol eden arka plan zamanlayıcısı
- Eski ve yeni sayfa içerikleri arasındaki metin farklarının üretimi
- Google Gemini ile Türkçe değişiklik özeti
- Başarısız yapay zekâ işlemleri için yeniden deneme desteği
- SQLite üzerinde site, snapshot, değişiklik ve özet kayıtları
- Yerel host, özel IP ve izin verilmeyen portlara karşı URL güvenlik kontrolleri

## Teknolojiler

- Go 1.23+
- Fiber — HTTP framework
- GORM — veritabanı katmanı
- SQLite — kalıcı veri deposu
- goquery — HTML içeriğini ayrıştırma
- robfig/cron — periyodik görevler
- Google Gemini API — değişikliklerin analiz edilmesi

## Proje Yapısı

```text
backend/
├── config/       Ortam değişkenlerinin yüklenmesi
├── database/     SQLite bağlantısı ve otomatik migration
├── handlers/     HTTP istekleri ve yanıtları
├── models/       GORM veri modelleri
├── routes/       API rota tanımları
├── services/     Scraper, fark algoritması, Gemini ve izleme işlemleri
├── storage/      Varsayılan SQLite veritabanı klasörü
├── main.go       Uygulama başlangıç noktası
└── go.mod        Go modülü ve bağımlılıklar
```

## Gereksinimler

- Go 1.23 veya üzeri
- İnternete erişebilen bir ortam
- Google AI Studio üzerinden alınmış bir Gemini API anahtarı

## Kurulum

Projeyi klonladıktan sonra terminalde proje klasörüne girin:

```powershell
cd C:\Users\User\Desktop\backend
```

Bağımlılıkları indirin:

```powershell
go mod download
```

Örnek ortam dosyasını kopyalayın:

```powershell
Copy-Item .env.example .env
```

`.env` dosyasındaki `GEMINI_API_KEY` değerini kendi API anahtarınızla güncelleyin:

```env
PORT=8080
DATABASE_PATH=storage/database.sqlite
GEMINI_API_KEY=your-gemini-api-key
GEMINI_MODEL=models/gemini-3.5-flash-lite
FETCH_TIMEOUT_SECONDS=20
AI_TIMEOUT_SECONDS=45
```

> `.env` dosyasını kaynak kontrolüne eklemeyin ve API anahtarınızı paylaşmayın.

## Çalıştırma

Uygulamayı geliştirme modunda çalıştırın:

```powershell
go run .
```

Varsayılan adres:

```text
http://localhost:8080
```

Derlenmiş çalıştırılabilir dosya oluşturmak için:

```powershell
go build -o backend.exe .
```

Ardından uygulamayı başlatın:

```powershell
.\backend.exe
```

## Ortam Değişkenleri

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `PORT` | `8080` | REST API sunucusunun dinlediği port |
| `DATABASE_PATH` | `storage/database.sqlite` | SQLite veritabanı dosya yolu |
| `GEMINI_API_KEY` | Boş | Google Gemini API anahtarı |
| `GEMINI_MODEL` | `gemini-2.5-flash` | Kullanılacak Gemini model adı |
| `FETCH_TIMEOUT_SECONDS` | `20` | Web sayfası indirme zaman aşımı |
| `AI_TIMEOUT_SECONDS` | `45` | Gemini isteklerinin zaman aşımı |

## Çalışma Mantığı

1. Yeni bir site oluşturulduğunda ilk sayfa içeriği çekilir ve başlangıç snapshot'ı kaydedilir.
2. Arka plan görevi, aktif siteleri dakikada bir kontrol eder.
3. Site `check_interval` süresini doldurduğunda sayfa yeniden çekilir.
4. İçeriğin hash değeri değiştiyse yeni snapshot ve bekleyen bir değişiklik kaydı oluşturulur.
5. Bekleyen değişiklikler Gemini API tarafından analiz edilir.
6. Sonuç, özet ve ayrıntılı değişiklikler halinde SQLite'a kaydedilir.
7. İşlem başarısız olursa değişiklik `failed` durumuna geçer ve API üzerinden yeniden denenebilir.

## API Kullanımı

Tüm uç noktalar `/api` ön ekiyle kullanılır.

### Site Ekle

```http
POST /api/sites
Content-Type: application/json
```

```json
{
  "name": "Örnek Site",
  "url": "https://example.com",
  "check_interval": 60
}
```

```powershell
$body = @{
  name = "Örnek Site"
  url = "https://example.com"
  check_interval = 60
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/sites" -ContentType "application/json" -Body $body
```

`check_interval` değeri 1 ile 10080 dakika arasında olmalıdır.

### Siteleri Listele

```http
GET /api/sites
```

### Site Detayı

```http
GET /api/sites/:id
```

### Site Güncelle

```http
PATCH /api/sites/:id
Content-Type: application/json
```

```json
{
  "name": "Yeni Ad",
  "url": "https://example.org",
  "is_active": true,
  "check_interval": 30
}
```

Tüm alanlar isteğe bağlıdır. URL değiştiğinde yeni URL için başlangıç snapshot'ı oluşturulur.

### Site Sil

```http
DELETE /api/sites/:id
```

İlgili snapshot, değişiklik ve özet kayıtları da silinir.

### Site Değişiklik Geçmişi

```http
GET /api/list/:siteId
```

Yanıt, site bilgilerini ve değişikliklerin durumunu, farkını ve varsa Gemini özetini döndürür.

### Değişiklik Detayı

```http
GET /api/changes/:id
```

### Başarısız Değişikliği Yeniden Dene

```http
POST /api/changes/:id/retry
```

Yalnızca `failed` durumundaki değişiklikler yeniden denenebilir.

## Değişiklik Durumları

| Durum | Açıklama |
|---|---|
| `pending` | Gemini analizi bekliyor |
| `processing` | Gemini analizi devam ediyor |
| `completed` | Özet başarıyla oluşturuldu |
| `failed` | API veya işleme hatası oluştu |

## Güvenlik ve Sınırlamalar

- Yalnızca mutlak HTTP veya HTTPS adresleri kabul edilir.
- URL'lerde kullanıcı bilgisi bulunamaz.
- Portlar yalnızca 80 ve 443 olabilir.
- `localhost`, `.localhost`, `.local` ve özel/yerel IP adresleri reddedilir.
- HTTP yanıtları en fazla 5 MB ile sınırlandırılır.
- Sayfa içeriğinin en fazla ilk analiz alanları; script, stil, navigasyon, footer, header ve benzeri alanlar çıkarılır.
- İzlenen sayfa içeriği Gemini API'ye gönderilir; hassas veya yetkisiz sayfalar eklemeyin.

## Test

Testleri çalıştırın:

```powershell
go test ./...
```

## Üretim İçin Kısa Notlar

- Gemini API anahtarını ortam değişkeni olarak yönetin.
- Veritabanı dosyasını yedekleyin.
- API'yi bir ters proxy veya TLS katmanı arkasında çalıştırın.
- Uygulamayı tek örnek olarak çalıştırırken zamanlayıcı kaydı tek iş parçacığında yönetecek şekilde tasarlanmıştır.