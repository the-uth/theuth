# Theuth

**Theuth**, web sitelerini otomatik olarak izleyen, içerik değişikliklerini tespit eden ve geçmiş kayıtlarını tutan bir web izleme platformudur. Yapay zekâ destekli analiz ile değişiklikleri anlamlandırmayı ve özetlemeyi amaçlar.

**Teknolojiler:** Go, Svelte, Vite, SQLite, GORM, Google Gemini AI.

**Özellikler:**

- Web sitesi izleme
- Otomatik içerik tarama
- Değişiklik tespiti
- Snapshot ve geçmiş kayıtları
- Zaman çizelgesi
- Yapay zekâ destekli analiz ve özetleme

## Kurulum

**Theuth** iki kısımdan oluşur: Backend ve Frontend.

### Gereksinimler

- Go
- Node.js ve npm
- Git

**Not:** Backend, CGO kapalı olarak derlenebildiğinden GCC veya MinGW kurulumuna ihtiyaç duymaz.

### 1. Projeyi Klonlama

```bash
git clone https://github.com/the-uth/theuth.git
cd theuth
```

### 2. Backend Kurulumu

Backend klasörüne gidin:

```bash
cd backend
```

Ortam değişkenleri dosyasını oluşturun:

```bash
copy .env.example .env
```

`.env` dosyasını açarak gerekli ayarları yapılandırın:

```env
PORT=8080
DATABASE_PATH=storage/database.sqlite

GEMINI_API_KEY=your_api_key
GEMINI_MODEL=models/gemini-3.5-flash-lite

FETCH_TIMEOUT_SECONDS=20
AI_TIMEOUT_SECONDS=45
```

Go bağımlılıklarını yükleyin:

```bash
go mod download
```

Backend uygulamasını CGO olmadan derleyin:

```bash
set CGO_ENABLED=0
go build -o backend.exe .
```

Uygulamayı başlatın:

```bash
backend.exe
```

### 3. Frontend Kurulumu

Yeni bir terminal açarak frontend klasörüne gidin:

```bash
cd frontend
```

Bağımlılıkları yükleyin:

```bash
npm install
```

Geliştirme sunucusunu başlatın:

```bash
npm run dev
```

Frontend, Vite geliştirme sunucusu üzerinden çalışacaktır.

## Veritabanı

Theuth, verilerini SQLite veritabanında saklar. Veritabanı işlemleri GORM üzerinden gerçekleştirilir.

Varsayılan veritabanı konumu:

```text
backend/storage/database.sqlite
```

Veritabanı, uygulama tarafından otomatik olarak oluşturulur.

## Yapay Zekâ

Theuth, değişikliklerin analiz edilmesi ve özetlenmesi için Google Gemini API kullanır.

Yapay zekâ özelliklerinin çalışabilmesi için `.env` dosyasına geçerli bir Gemini API anahtarı eklenmelidir.

## Güvenlik

- API anahtarlarınızı `.env` dosyasında saklayın.
- `.env` dosyasını GitHub'a yüklemeyin.
- Veritabanı dosyalarını herkese açık depolarda paylaşmayın.

## Lisans

Lisans bilgileri için proje deposunu inceleyebilirsiniz.