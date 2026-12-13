const dateFormat = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'medium' });
const timeFormat = new Intl.DateTimeFormat('tr-TR', { timeStyle: 'short' });
const dateTimeFormat = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'medium', timeStyle: 'short' });

export const formatDate = (iso) => (iso ? dateFormat.format(new Date(iso)) : '—');
export const formatTime = (iso) => (iso ? timeFormat.format(new Date(iso)) : '—');
export const formatDateTime = (iso) => (iso ? dateTimeFormat.format(new Date(iso)) : 'Henüz kontrol edilmedi');

export const STATUS_META = {
  pending: { label: 'Analiz bekleniyor', dot: 'bg-g600', text: 'text-g900' },
  processing: { label: 'Analiz ediliyor…', dot: 'bg-brand', text: 'text-brand' },
  completed: { label: 'Tamamlandı', dot: 'bg-ok', text: 'text-ok' },
  failed: { label: 'Başarısız', dot: 'bg-danger', text: 'text-danger' },
};

export const DETAIL_TYPE_LABELS = {
  added: 'Eklendi',
  removed: 'Kaldırıldı',
  updated: 'Güncellendi',
};
