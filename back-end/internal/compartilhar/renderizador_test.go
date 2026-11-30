package compartilhar

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"

	"golang.org/x/image/font/basicfont"
)

func fotoSolida(t *testing.T, w, h int, cor color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, cor)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func decodificar(t *testing.T, dados []byte) image.Image {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(dados))
	if err != nil {
		t.Fatalf("saída não é um JPEG válido: %v", err)
	}
	return img
}

func proximo(a color.Color, b color.RGBA, tolerancia int) bool {
	r, g, bl, _ := a.RGBA()
	d := func(x uint32, y uint8) int {
		v := int(x>>8) - int(y)
		if v < 0 {
			v = -v
		}
		return v
	}
	return d(r, b.R) <= tolerancia && d(g, b.G) <= tolerancia && d(bl, b.B) <= tolerancia
}

func TestRenderizarGeraJPEGPadronizado(t *testing.T) {
	vermelho := color.RGBA{200, 30, 30, 255}
	dados, err := NovoRenderizadorJPEG().Renderizar(Cartao{
		NomePopular:    "Capivara",
		NomeCientifico: "Hydrochoerus hydrochaeris",
		Local:          "Bosque da UFRPE",
		Horario:        "15h42",
		Foto:           fotoSolida(t, 450, 600, vermelho),
	})
	if err != nil {
		t.Fatal(err)
	}
	img := decodificar(t, dados)
	if b := img.Bounds(); b.Dx() != largura || b.Dy() != altura {
		t.Fatalf("dimensões %dx%d, esperado %dx%d", b.Dx(), b.Dy(), largura, altura)
	}
	if !proximo(img.At(400, 192), corVerdeEscuro, 14) {
		t.Errorf("faixa do título deveria ser verde escura, veio %v", img.At(400, 192))
	}
	if !proximo(img.At(350, 700), vermelho, 20) {
		t.Errorf("a foto do animal deveria ocupar o quadro, veio %v", img.At(350, 700))
	}
	if !proximo(img.At(1180, 600), corCreme, 14) {
		t.Errorf("fundo deveria ser creme, veio %v", img.At(1180, 600))
	}
}

func TestRenderizarSemFotoUsaPlaceholder(t *testing.T) {
	for nome, foto := range map[string][]byte{"nula": nil, "inválida": []byte("não é imagem")} {
		t.Run(nome, func(t *testing.T) {
			dados, err := NovoRenderizadorJPEG().Renderizar(Cartao{NomePopular: "Sapo-cururu", Local: "Açude", Horario: "7h05", Foto: foto})
			if err != nil {
				t.Fatal(err)
			}
			img := decodificar(t, dados)
			if !proximo(img.At(90, 420), color.RGBA{40, 120, 80, 255}, 14) {
				t.Errorf("placeholder deveria ser verde, veio %v", img.At(90, 420))
			}
		})
	}
}

func TestRenderizarAceitaPNGComoFoto(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 90, 60))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	if err := encodePNG(&buf, img); err != nil {
		t.Fatal(err)
	}
	if _, err := NovoRenderizadorJPEG().Renderizar(Cartao{NomePopular: "Teste", Foto: buf.Bytes()}); err != nil {
		t.Fatal(err)
	}
}

func TestRenderizarTextosExtremosNaoFalham(t *testing.T) {
	casos := map[string]Cartao{
		"vazio": {},
		"longos": {
			NomePopular:    strings.Repeat("Superlongonome ", 10),
			NomeCientifico: strings.Repeat("Hydrochoerus hydrochaeris ", 8),
			Local:          strings.Repeat("Praça ", 40),
			Horario:        strings.Repeat("9", 40),
		},
		"palavra sem espaços": {NomePopular: strings.Repeat("W", 80), Local: strings.Repeat("M", 200)},
		"acentos e emoji":     {NomePopular: "Pererê-açu 🐊", NomeCientifico: "Çãõ éÉ", Local: "Ñandú — ’ “ ”", Horario: "23h59"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			dados, err := NovoRenderizadorJPEG().Renderizar(c)
			if err != nil {
				t.Fatal(err)
			}
			decodificar(t, dados)
		})
	}
}

func TestQuebrarPreferePontosNaturais(t *testing.T) {
	f := basicfont.Face7x13
	casos := []struct {
		texto string
		larg  int
		quer  []string
	}{
		{"Coruja-buraqueira", 7 * 10, []string{"Coruja-", "buraqueira"}},
		{"Bosque da UFRPE", 7 * 10, []string{"Bosque da", "UFRPE"}},
		{"abcdefghijklmnop", 7 * 5, []string{"abcde", "fghij", "klmno", "p"}},
		{"curto", 7 * 20, []string{"curto"}},
		{"", 100, nil},
	}
	for _, c := range casos {
		got := quebrar(f, c.texto, c.larg)
		if strings.Join(got, "|") != strings.Join(c.quer, "|") {
			t.Errorf("quebrar(%q) = %q, esperado %q", c.texto, got, c.quer)
		}
	}
}

func TestAbreviarCabeNaLargura(t *testing.T) {
	f := basicfont.Face7x13
	got := abreviar(f, "um texto bem comprido demais", 7*12)
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("esperava reticências, veio %q", got)
	}
	if larguraTexto(f, got) > 7*12 {
		t.Fatalf("%q ultrapassa a largura", got)
	}
}

func TestRecorteCentralMantemProporcao(t *testing.T) {
	casos := []image.Rectangle{image.Rect(0, 0, 450, 600), image.Rect(0, 0, 1600, 900), image.Rect(10, 20, 110, 420)}
	for _, b := range casos {
		r := recorteCentral(b, 604, 691)
		if !r.In(b) {
			t.Errorf("recorte %v fora de %v", r, b)
		}
		desvio := r.Dx()*691 - r.Dy()*604
		if desvio < 0 {
			desvio = -desvio
		}
		if desvio > 691 {
			t.Errorf("recorte %v não respeita a proporção do quadro", r)
		}
	}
}
