package dugum

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//  2. vektor.dat sonuna ekleyiniz → fsync
//  3. Ancak bundan sonra nil döndürünüz.
//
//	Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.

import (
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"

	"vektordeposu/vektor" // Sonuc
)

type DiskDepo struct {
	klasor string
	metinDosya  *os.File
	vektorDosya *os.File
	ofset       map[uint64]int64 // id → metin.dat'taki yeri
	metinSon    int64  
	// TODO: açık dosyalar, id → ofset haritası, mmap edilmiş bölge, kilitler...
}

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
		m, err := os.OpenFile(filepath.Join(klasor, "metin.dat"), os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

		v, err :=
	os.OpenFile(filepath.Join(klasor,"vektor.dat"),
	os.O_RDWR|os.O_CREATE|os.O_APPEND,0o644)
		if err != nil{
			return nil, err
		}


	return &DiskDepo{klasor: klasor, metinDosya: m, vektorDosya: v}, 
	ofset: map[uint64]int64{}}, nil
	
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
		_, varMi := d.ofset[id]
	if varMi {
		return nil
	}
	kayit := kayitYap(id, metin)
	_, err :=
d.metinDosya.Write(kayit)
if err != nil {
		return err
	}

	err = d.metinDosya.Sync() // diske ulaştığından emin ol
	if err != nil {
		return err
	}
	vk := make([]byte, 8+len(v))
	binary.LittleEndian.PutUint64(vk[0:8], id)
	copy(vk[8:], v)

	_, err = d.vektorDosya.Write(vk)
	if err != nil {
		return err
	}

	err = d.vektorDosya.Sync()
	if err != nil {
		return err
	}
	d.ofset[id] = d.metinSon
	d.metinSon += int64(len(kayit))
	return nil
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// TODO: id → ofset haritasından metin.dat'taki yeri bulunuz (pread kullanılabilir).
	return "", false, ErrYapilmadi
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	// TODO
	return nil, ErrYapilmadi
}

func (d *DiskDepo) Sayi() int {
		return len(d.ofset)
}

func (d *DiskDepo) Kapat() error {
	// TODO: munmap, close
	return nil
}

func kayitYap(id uint64, metin string) []byte {
	m := []byte(metin)
	b := make([]byte, 16+len(m))

binary.LittleEndian.PutUint64(b[0:8], id)
binary.LittleEndian.PutUint32(b[8:12], uint32(len(m)))
binary.LittleEndian.PutUint32(b[12:16], crc32.ChecksumIEEE(m))
	copy(b[16:],m)
	return b


}