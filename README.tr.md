# Altını spot fiyatına getirmek

**In English: [README.md](README.md)**

Bedava, canlı ve geçmişi olan altın fiyatı bir vadeli kontratın fiyatıdır; o da spot
altının, yani aracı kurumda gördüğün fiyatın yaklaşık altı dolar üstünde durur. Buradaki
yöntem onu günde tek bir sayıyla spota getiriyor. Sayı herkese açık verilerden
hesaplanıyor: anahtar yok, abonelik yok, günde on iki istek ve yaklaşık 150 KB.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/week-tr-dark.svg">
  <img alt="21–28 Aralık 2026'da spot altının kaç dolar üstünde: kontrat 4 ile 8 dolar arasında yukarıda, günün çarpanıyla sıfırın çevresinde" src="docs/img/week-tr-light.svg">
</picture>

| | Kontrat | Günün çarpanıyla |
|---|---:|---:|
| Tipik bir dakikada | 6,06 $ | **0,34 $** |
| 100 dakikanın 95'inde en çok | 6,83 $ | **1,19 $** |
| En kötü dakikada | 8,59 $ | **2,16 $** |
| Noel'den sonraki ilk beş dakikada | 5,56 $ | **0,14 $** |

Her ikisinin, spot fiyatı veren herkese açık on bir kaynağın ortancasına uzaklığı; 21–28
Aralık 2026'da altın işlem görürken kaydedilen 4.909 dakika. Kaynaklar Swissquote,
gold-api.com, Hyperliquid'in kendi altın fiyatı ve sekiz borsanın altın endeksi. Çarpan bu
endekslerin dördünden hesaplandığı için öbür yedi kaynağa ayrıca bakıldı, sonuç hemen hemen aynı:
tipik bir dakikada 0,33 $, 100 dakikanın 95'inde en çok 1,16 $.

Yöntem [Trader](https://github.com/ysabanci/trader)'ın altın grafiği için yazıldı ve orada
çalışıyor ([canlı gör](https://trader.yigitsabanci.com/demo)).

## Sorun

Binance'in XAUUSDT kontratı iyi bir altın grafiği çizer: bedava, canlı akıyor, geçmişi
var ve mumları gerçek piyasanın biçiminde. Ama bu, USDT ile fiyatlanan süresiz bir vadeli
kontrat; alıp satanların ona verdiği fiyat altının kendi fiyatından uzaklaşıyor. Dünün
tepesini bu grafikte işaretleyip emri aracı kurumda verirsen emir altı dolar kayar.

Grafikten altı dolar düşmek uzun süre işe yaramaz:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/year-tr-dark.svg">
  <img alt="İlk yılında kontrat gün gün spot altının ne kadar üstünde: yüzde 0,40 üstü ile yüzde 0,12 altı arasında, sonda yüzde 0,15 üstünde" src="docs/img/year-tr-light.svg">
</picture>

Kontrat ilk yılında spotun %0,40 üstü ile %0,12 altı arasında gezdi; fark bir günden
ötekine tipik olarak 0,85 $ değişiyor.

Başka bir fiyatı çizmek de olmuyor. Bedava spot fiyatları tek bir sayıdan ibaret, geçmişi
yok. Borsaların altın endekslerinin geçmişi var ama mumları kötü: 55 gün boyunca kontratın
15 dakikalık mumlarındaki fiyat boşlukları COMEX'inkilerle 100'de 95 örtüştü, bir endeksin
mumlarındakiler ise yalnız 73.

## Fikir

Mumun biçimi kontrattan, seviyesi endekslerden gelsin.

Altın kontratı olan borsalar bir de endeks yayımlar: spot altının onlara göre kaç para
ettiği. Kontrat günde bir kez bunların dördüyle karşılaştırılıyor:

```mermaid
flowchart TB
  I["Altın endeksleri<br/>Kraken, Binance,<br/>Bybit, OKX"] --> R
  U["USDT kaç dolar<br/>Coinbase"] --> R
  C["Kontrat<br/>Binance XAUUSDT"] --> R["Son 16 açık çeyrek saat<br/>endeks ÷ kontrat"]
  R -->|"ortanca"| F["Bütün gün için<br/>tek çarpan"]
  F --> P["Her mum ve canlı fiyat<br/>× çarpan"]
  C --> P
```

1. Altının işlem günü New York saatiyle 17:00'de biter. Oradan geriye doğru, altının açık
   olduğu son 16 çeyrek saati al.
2. Her birinde her endeksi kontrata böl. Binance, Bybit ve OKX'inki USDT cinsinden, önce
   dolara çevriliyor.
3. Bir endeksin 16 oranının ortancası onun cevabı, dört cevabın ortancası da günün çarpanı.
   28 Aralık 2026 için 0,998501 çıktı.
4. Ertesi işlem gününün bütün fiyatlarını bununla çarp, mumları da canlı fiyatı da: 3606,06
   olur 3600,65.

**Neden günde bir kez?** Bütün gün tek çarpan olunca mumun biçimi bozulmuyor ve çizilmiş
hiçbir şey yerinden oynamıyor. Endeksleri dakika dakika izleyen bir çarpan spota daha yakın
dururdu ama grafiği bakanın gözü önünde yeniden çizerdi.

**Neden ortanca?** Tek bir tuhaf çeyrek saat ya da yanlış veren, susan tek bir borsa sonucu
pek oynatmıyor.

## Erken biten gün

İlk adım altının ne zaman açık olduğunu soruyor; saat bunu bilmez.

24 Aralık'ta altın New York saatiyle 13:45'te, üç saatten biraz fazla erken kapandı. O andan
sonra endeksler yerinde durdu, kontrat ise onu tutacak bir şey olmadan işlem görmeyi sürdürdü
ve üç dolara yakın kaydı. Saate göre son dört saat işte bu kaymayı ölçer; ertesi işlem
gününün tamamı 2,83 $ yanlış olurdu.

Yarım günlerin listesini her yıl elle tutmak gerekirdi. Oysa endeksler bunu kendileri ele
veriyor:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/eve-tr-dark.svg">
  <img alt="24 Aralık'ın her çeyrek saatinde endekslerin oynaması: New York saatiyle 13:45'e kadar on binde 7 ile 31 arası, sonra 4'ün altında. Altının işlem gördüğü son dört saatle ertesi gün 0,19 dolar, saate göre son dört saatle 2,83 dolar fark" src="docs/img/eve-tr-light.svg">
</picture>

Bu yüzden bir çeyrek saat, endeksler on binde 5 ya da daha çok oynadıysa açık sayılıyor;
iki yanındaki çeyrek saatlerle birlikte bakılıyor. Kaydedilen haftada bu kural 617 çeyrek
saatin hepsinde doğru çıktı.

## Bir şey eksik kalırsa

- Dört endeksten ikisi yetiyor.
- Daha azı cevap verirse ya da çarpan bir önceki gününkinden %0,6'dan fazla uzaksa 50 dakika
  boyunca her dakika yeniden deneniyor. (Yılın en büyük gerçek değişimi %0,34 idi.) Altın
  17:00'den sonra bir saat ara veriyor; kimse o çarpanla işlem yapmadan önce vakit var.
- Yine olmazsa o günün tamamında bir önceki günün çarpanı kullanılıyor. Bunun bedeli yaklaşık
  bir dolar.
- Her yeni çarpan saklanması için programa veriliyor; yeniden başlayınca aynı fiyatlar
  görünüyor.

## Nerede yetmiyor

- Günde tek sayı, gün içinde olanı izleyemez. 24 Aralık'ta düzeltilmiş fiyat kapanışa doğru
  spotun 1,67 $ altına inmişti.
- Karşılaştırma tek bir haftayı kapsıyor, o da sakin bir hafta. Kayıt Ocak 2027'nin ortasına,
  yılbaşı kapanışının sonrasına kadar sürüyor.
- `days.txt`'teki eski günler daha az endekse dayanıyor: Mayıs 2026'ya kadar yalnız Binance,
  sonra Bybit, Ağustos'tan beri Kraken, 18 Aralık'tan beri OKX.
- Bu, grafiğin seviyesini düzeltir. Kimsenin işlem yapacağı bir fiyat değildir.
- Adresler borsaların kendi adresleri. Her birinin şartları var ve bazıları her ülkeye cevap
  vermiyor: Binance ABD'ye cevap vermiyor.

## Çalıştırma

Go 1.26 yeterli, başka bir şey kurulmuyor.

```sh
go run ./cmd/goldspot                    # kontratın şu anki fiyatı, günün çarpanı, spot
go run ./cmd/goldspot -day 2026-12-28    # o günün çarpanı neyden hesaplandı
go run ./cmd/goldspot -table             # bütün yıl baştan, bir dakika kadar sürer
go run ./measure                         # yukarıdaki tablo ve grafikler
go test ./...                            # internetsiz
```

```
$ go run ./cmd/goldspot -day 2026-12-28
2026-12-28 opens Sun 27 Dec 22:00 UTC
read from  Thu 24 Dec 14:45 to Thu 24 Dec 18:45
left out   13 quarter hours after it: open by the calendar, but gold stood still
binance    ×0.998505
bybit      ×0.998649
kraken     ×0.998498
okx        ×0.998490
factor     ×0.998501
```

Bir programın içinde:

```go
days := goldspot.New()             // days.txt'teki yıl
go days.Run(ctx, save)             // sonra her gün, açılırken
days.Price(time.Now(), 3606.06)    // 3600.65
```

- [`factor.go`](factor.go): yöntemin kendisi; hangi çeyrek saatler açıktı, oranlar, ortancalar
- [`sources.go`](sources.go): altı adres ve her birinin nasıl okunduğu
- [`calendar.go`](calendar.go): altının işlem günü, New York saatiyle 17:00'den 17:00'ye
- [`run.go`](run.go): her gün açılırken yapılan hesap ve hesaplanamazsa yerine geçen
- [`days.txt`](days.txt): kontratın ilk gününden, 12 Aralık 2025'ten beri her günün çarpanı
- [`measure/`](measure): kaydedilen hafta, tablo ve grafikler

Kayıtta yalnız kaynaklardan hesaplanan şey var: her dakika için spotun kontrata oranı.
Borsaların kendi fiyatları içinde değil.

## Haklar

© 2026 Yiğit Sabancı. Tüm hakları saklıdır. Kod okunmak ve incelenmek üzere paylaşıldı;
kullanmak yazılı izin gerektirir. Bkz. [LICENSE](LICENSE).
