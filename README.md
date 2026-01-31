# CLI Tabanlı Log Analiz ve Uyarı Aracı (Go)

Bu proje, sistem loglarını (auth.log, syslog, nginx, ufw vb.) analiz eden, belirlenen kurallara göre uyarı üreten ve sonuçları raporlayan bir komut satırı (CLI) aracıdır. Go dili ile geliştirilen uygulama, logları hem dosya bazlı okuyabilir hem de gerçek zamanlı olarak takip edebilir. Ayrıca Docker konteyneri içerisinde çalıştırılmaya uygundur.

## Özellikler

Uygulama birden fazla log dosyasını aynı anda okuyabilir ve analiz edebilir. "Tail" modu sayesinde dosyalara eklenen yeni satırları anlık olarak izler. Tespit işlemi, basit metin araması yerine YAML dosyasında tanımlanan Regex kurallarına göre yapılır. Analiz sonucunda oluşan veriler (zaman damgası, kaynak dosya, tespit edilen veri vb.) CSV formatında dışa aktarılır. Kullanımı kolaylaştırmak adına etkileşimli bir menü seçeneği de bulunmaktadır.

## Kurulum ve Kullanım (Yerel)

Çalıştırmak için bilgisayarınızda Go 1.22 veya üzeri bir sürümün yüklü olması gerekir.

**Etkileşimli Menü:**

Uygulamayı menü üzerinden yönetmek için aşağıdaki komutu çalıştırabilirsiniz:

```bash
go run ./cmd/logtool