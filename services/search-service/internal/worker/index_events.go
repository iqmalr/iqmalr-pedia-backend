package worker

// Paket worker menampung konsumen pesan asinkron (RabbitMQ) sesuai 00-architecture-overview.md:
// event product.created / product.updated dipublikasikan Product Service dan dikonsumsi Search Service
// untuk mengisi/memperbarui indeks Elasticsearch.
//
// Implementasi koneksi AMQP + handler indexing dilakukan pada milestone infrastruktur antrean;
// HTTP API tetap membaca dari Elasticsearch yang sudah terisi oleh pipeline tersebut.

// IndexEventConsumer placeholder untuk wire-up RabbitMQ nanti.
type IndexEventConsumer struct{}
