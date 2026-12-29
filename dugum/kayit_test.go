package dugum

import (
	"bytes"
	"testing"
)

// kayitYap(7, "kuşak") sonucunun olması gereken hâli.
// "kuşak" 5 harftir ama 6 bayttır: ş harfi UTF-8'de 2 bayt yer kaplar.
func TestKayitYap(t *testing.T) {
	beklenen := []byte{
		7, 0, 0, 0, 0, 0, 0, 0, // id: 8 bayt
		6, 0, 0, 0, // uzunluk: 4 bayt
		0x4A, 0x32, 0x99, 0xF3, // crc32: 4 bayt
		'k', 'u', 0xC5, 0x9F, 'a', 'k', // metin
	}
	gelen := kayitYap(7, "kuşak")
	if len(gelen) != len(beklenen) {
		t.Fatalf("kayıt %d bayt olmalıydı, %d bayt geldi", len(beklenen), len(gelen))
	}
	parcalar := []struct {
		ad       string
		bas, son int
	}{{"id", 0, 8}, {"uzunluk", 8, 12}, {"crc32", 12, 16}, {"metin", 16, 22}}
	for _, p := range parcalar {
		if !bytes.Equal(gelen[p.bas:p.son], beklenen[p.bas:p.son]) {
			t.Errorf("%s kısmı yanlış (bayt %d-%d): beklenen %v, gelen %v",
				p.ad, p.bas, p.son-1, beklenen[p.bas:p.son], gelen[p.bas:p.son])
		}
	}
}
