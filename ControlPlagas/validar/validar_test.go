package validar

import "testing"

func TestValidaciones(t *testing.T) {
	if _, err := Obligatorio("nombre", "   "); err == nil {
		t.Error("Obligatorio aceptó un texto vacío")
	}
	if v, err := Obligatorio("nombre", "  Ana  "); err != nil || v != "Ana" {
		t.Errorf("Obligatorio: %q %v", v, err)
	}
	casosDigitos := map[string]bool{"1712345678": true, "171234567": false, "17123456AB": false}
	for texto, valido := range casosDigitos {
		if _, err := Digitos("cédula", texto, 10); valido != (err == nil) {
			t.Errorf("Digitos(%q): %v", texto, err)
		}
	}
	casosFecha := map[string]bool{"2026-12-14": true, "2026-02-30": false, "14/12/2026": false}
	for texto, valido := range casosFecha {
		if _, _, err := Fecha("fecha", texto); valido != (err == nil) {
			t.Errorf("Fecha(%q): %v", texto, err)
		}
	}
	casosTel := map[string]bool{"022456789": true, "0998765432": true, "12345": false}
	for texto, valido := range casosTel {
		if _, err := Telefono(texto); valido != (err == nil) {
			t.Errorf("Telefono(%q): %v", texto, err)
		}
	}
}
