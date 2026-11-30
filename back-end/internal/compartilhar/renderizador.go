package compartilhar

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"math"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const (
	largura       = 1199
	altura        = 1312
	qualidadeJPEG = 90
	kappa         = 0.5523
)

var (
	corCreme       = color.RGBA{246, 241, 227, 255}
	corCartao      = color.RGBA{234, 229, 214, 255}
	corVerdeEscuro = color.RGBA{36, 72, 36, 255}
	corVerdeMedio  = color.RGBA{72, 125, 50, 255}
	corVerdeClaro  = color.RGBA{122, 168, 58, 255}
	corVerdeLima   = color.RGBA{160, 205, 70, 255}
	corTexto       = color.RGBA{34, 44, 34, 255}
	corTextoSuave  = color.RGBA{52, 62, 50, 255}
	corBranco      = color.RGBA{255, 255, 255, 255}
	corSombra      = color.NRGBA{0, 0, 0, 12}
)

type estilo int

const (
	regular estilo = iota
	negrito
	italico
	negritoItalico
)

type chaveFace struct {
	e   estilo
	tam float64
}

type trajeto func(r *vector.Rasterizer, dx, dy float32)

type RenderizadorJPEG struct{}

func NovoRenderizadorJPEG() *RenderizadorJPEG { return &RenderizadorJPEG{} }

func (RenderizadorJPEG) Renderizar(c Cartao) ([]byte, error) {
	p, err := novoPintor()
	if err != nil {
		return nil, err
	}
	p.desenhar(c)
	if p.erro != nil {
		return nil, p.erro
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, p.tela, &jpeg.Options{Quality: qualidadeJPEG}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type pintor struct {
	tela   *image.RGBA
	fontes map[estilo]*opentype.Font
	faces  map[chaveFace]font.Face
	erro   error
}

func novoPintor() (*pintor, error) {
	brutos := map[estilo][]byte{
		regular:        goregular.TTF,
		negrito:        gobold.TTF,
		italico:        goitalic.TTF,
		negritoItalico: gobolditalic.TTF,
	}
	fontes := make(map[estilo]*opentype.Font, len(brutos))
	for e, dados := range brutos {
		f, err := opentype.Parse(dados)
		if err != nil {
			return nil, fmt.Errorf("fonte inválida: %w", err)
		}
		fontes[e] = f
	}
	return &pintor{
		tela:   image.NewRGBA(image.Rect(0, 0, largura, altura)),
		fontes: fontes,
		faces:  map[chaveFace]font.Face{},
	}, nil
}

func (p *pintor) face(e estilo, tam float64) font.Face {
	k := chaveFace{e, tam}
	if f, ok := p.faces[k]; ok {
		return f
	}
	f, err := opentype.NewFace(p.fontes[e], &opentype.FaceOptions{Size: tam, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		if p.erro == nil {
			p.erro = err
		}
		return basicfont.Face7x13
	}
	p.faces[k] = f
	return f
}

func (p *pintor) desenhar(c Cartao) {
	draw.Draw(p.tela, p.tela.Bounds(), image.NewUniform(corCreme), image.Point{}, draw.Src)
	p.decoracaoSuperior()
	p.cabecalho()
	p.faixa()
	p.rodape()
	p.quadroFoto(c.Foto)
	p.painel(c)
}

func (p *pintor) preencher(limites image.Rectangle, cor color.Color, t trajeto) {
	limites = limites.Intersect(p.tela.Bounds())
	if limites.Empty() {
		return
	}
	r := vector.NewRasterizer(limites.Dx(), limites.Dy())
	t(r, float32(limites.Min.X), float32(limites.Min.Y))
	r.Draw(p.tela, limites, image.NewUniform(cor), image.Point{})
}

func limitesDe(margem float64, pontos ...[2]float64) image.Rectangle {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, pt := range pontos {
		minX, maxX = math.Min(minX, pt[0]), math.Max(maxX, pt[0])
		minY, maxY = math.Min(minY, pt[1]), math.Max(maxY, pt[1])
	}
	return image.Rect(int(math.Floor(minX-margem)), int(math.Floor(minY-margem)), int(math.Ceil(maxX+margem)), int(math.Ceil(maxY+margem)))
}

func trajetoRetanguloArredondado(x0, y0, x1, y1, raio float64) trajeto {
	raio = math.Min(raio, math.Min(x1-x0, y1-y0)/2)
	k := raio * kappa
	return func(r *vector.Rasterizer, dx, dy float32) {
		X := func(v float64) float32 { return float32(v) - dx }
		Y := func(v float64) float32 { return float32(v) - dy }
		r.MoveTo(X(x0+raio), Y(y0))
		r.LineTo(X(x1-raio), Y(y0))
		r.CubeTo(X(x1-raio+k), Y(y0), X(x1), Y(y0+raio-k), X(x1), Y(y0+raio))
		r.LineTo(X(x1), Y(y1-raio))
		r.CubeTo(X(x1), Y(y1-raio+k), X(x1-raio+k), Y(y1), X(x1-raio), Y(y1))
		r.LineTo(X(x0+raio), Y(y1))
		r.CubeTo(X(x0+raio-k), Y(y1), X(x0), Y(y1-raio+k), X(x0), Y(y1-raio))
		r.LineTo(X(x0), Y(y0+raio))
		r.CubeTo(X(x0), Y(y0+raio-k), X(x0+raio-k), Y(y0), X(x0+raio), Y(y0))
		r.ClosePath()
	}
}

func (p *pintor) retangulo(x0, y0, x1, y1, raio float64, cor color.Color) {
	p.preencher(limitesDe(1, [2]float64{x0, y0}, [2]float64{x1, y1}), cor, trajetoRetanguloArredondado(x0, y0, x1, y1, raio))
}

func (p *pintor) elipse(cx, cy, rx, ry float64, cor color.Color) {
	kx, ky := rx*kappa, ry*kappa
	t := func(r *vector.Rasterizer, dx, dy float32) {
		X := func(v float64) float32 { return float32(v) - dx }
		Y := func(v float64) float32 { return float32(v) - dy }
		r.MoveTo(X(cx+rx), Y(cy))
		r.CubeTo(X(cx+rx), Y(cy+ky), X(cx+kx), Y(cy+ry), X(cx), Y(cy+ry))
		r.CubeTo(X(cx-kx), Y(cy+ry), X(cx-rx), Y(cy+ky), X(cx-rx), Y(cy))
		r.CubeTo(X(cx-rx), Y(cy-ky), X(cx-kx), Y(cy-ry), X(cx), Y(cy-ry))
		r.CubeTo(X(cx+kx), Y(cy-ry), X(cx+rx), Y(cy-ky), X(cx+rx), Y(cy))
		r.ClosePath()
	}
	p.preencher(limitesDe(1, [2]float64{cx - rx, cy - ry}, [2]float64{cx + rx, cy + ry}), cor, t)
}

func (p *pintor) circulo(cx, cy, raio float64, cor color.Color) {
	p.elipse(cx, cy, raio, raio, cor)
}

func (p *pintor) poligono(cor color.Color, pontos ...[2]float64) {
	t := func(r *vector.Rasterizer, dx, dy float32) {
		for i, pt := range pontos {
			x, y := float32(pt[0])-dx, float32(pt[1])-dy
			if i == 0 {
				r.MoveTo(x, y)
			} else {
				r.LineTo(x, y)
			}
		}
		r.ClosePath()
	}
	p.preencher(limitesDe(1, pontos...), cor, t)
}

func (p *pintor) linha(x0, y0, x1, y1, espessura float64, cor color.Color) {
	dx, dy := x1-x0, y1-y0
	comp := math.Hypot(dx, dy)
	if comp == 0 {
		return
	}
	nx, ny := -dy/comp*espessura/2, dx/comp*espessura/2
	p.poligono(cor,
		[2]float64{x0 + nx, y0 + ny}, [2]float64{x1 + nx, y1 + ny},
		[2]float64{x1 - nx, y1 - ny}, [2]float64{x0 - nx, y0 - ny},
	)
	p.circulo(x0, y0, espessura/2, cor)
	p.circulo(x1, y1, espessura/2, cor)
}

func (p *pintor) folha(bx, by, px, py, larg float64, cor, nervura color.Color) {
	dx, dy := px-bx, py-by
	comp := math.Hypot(dx, dy)
	if comp == 0 {
		return
	}
	nx, ny := -dy/comp*larg, dx/comp*larg
	mx, my := bx+dx/2, by+dy/2
	c1x, c1y := mx+nx, my+ny
	c2x, c2y := mx-nx, my-ny
	t := func(r *vector.Rasterizer, ox, oy float32) {
		r.MoveTo(float32(bx)-ox, float32(by)-oy)
		r.QuadTo(float32(c1x)-ox, float32(c1y)-oy, float32(px)-ox, float32(py)-oy)
		r.QuadTo(float32(c2x)-ox, float32(c2y)-oy, float32(bx)-ox, float32(by)-oy)
		r.ClosePath()
	}
	p.preencher(limitesDe(2, [2]float64{bx, by}, [2]float64{px, py}, [2]float64{c1x, c1y}, [2]float64{c2x, c2y}), cor, t)
	if nervura != nil {
		p.linha(bx, by, bx+dx*0.82, by+dy*0.82, math.Max(2, larg*0.06), nervura)
	}
}

func (p *pintor) onda(cor color.Color, y0, c1y, c2y, y1 float64) {
	t := func(r *vector.Rasterizer, dx, dy float32) {
		Y := func(v float64) float32 { return float32(v) - dy }
		r.MoveTo(0-dx, Y(y0))
		r.CubeTo(float32(largura)*0.25-dx, Y(c1y), float32(largura)*0.65-dx, Y(c2y), float32(largura)-dx, Y(y1))
		r.LineTo(float32(largura)-dx, float32(altura)-dy)
		r.LineTo(0-dx, float32(altura)-dy)
		r.ClosePath()
	}
	p.preencher(image.Rect(0, int(math.Min(y0, math.Min(c1y, math.Min(c2y, y1))))-2, largura, altura), cor, t)
}

func (p *pintor) decoracaoSuperior() {
	p.circulo(0, 0, 120, corVerdeMedio)
	p.folha(0, 190, 200, 0, 62, corVerdeClaro, nil)
	p.folha(0, 120, 135, 0, 40, corVerdeEscuro, nil)
	p.folha(largura, 215, 1000, 30, 72, corVerdeMedio, corVerdeLima)
	p.folha(largura, 250, 1075, 18, 44, corVerdeClaro, nil)
	p.folha(largura, 130, 1120, 10, 36, corVerdeEscuro, nil)

	p.linha(84, 206, 128, 214, 7, corVerdeEscuro)
	p.linha(102, 148, 134, 176, 7, corVerdeEscuro)
	p.linha(152, 104, 168, 140, 7, corVerdeEscuro)
	p.linha(1100, 204, 1116, 228, 7, corVerdeEscuro)
	p.linha(1114, 246, 1150, 238, 7, corVerdeMedio)
	p.linha(1120, 274, 1152, 284, 7, corVerdeMedio)
}

func (p *pintor) cabecalho() {
	p.elipse(350, 140, 66, 15, corVerdeClaro)
	p.elipse(336, 148, 52, 11, corVerdeMedio)
	p.circulo(352, 76, 38, corVerdeEscuro)
	p.poligono(corVerdeEscuro, [2]float64{352 - 33, 76 + 18}, [2]float64{352 + 33, 76 + 18}, [2]float64{352, 76 + 78})
	p.circulo(352, 76, 23, corCreme)
	p.folha(352, 90, 366, 62, 9, corVerdeEscuro, nil)
	p.folha(352, 90, 338, 66, 7, corVerdeMedio, nil)

	const x = 428
	nome := "DiscoveryRural"
	tam := p.tamanhoParaLargura(negrito, nome, 480, 80)
	fn := p.face(negrito, tam)
	p.texto(fn, "Discovery", x, 100, corVerdeEscuro)
	p.texto(fn, "Rural", x+larguraTexto(fn, "Discovery"), 100, corVerdeClaro)

	slogan := "Conectando pessoas e natureza"
	ft := p.face(regular, p.tamanhoParaLargura(regular, slogan, 430, 30))
	p.texto(ft, slogan, x, 142, corTexto)
}

func (p *pintor) faixa() {
	p.retangulo(122, 178, 1092, 350, 86, corVerdeEscuro)

	p.retangulo(172, 238, 222, 306, 24, corBranco)
	p.retangulo(230, 238, 280, 306, 24, corBranco)
	p.retangulo(206, 252, 246, 272, 6, corBranco)
	p.circulo(197, 284, 15, corVerdeEscuro)
	p.circulo(255, 284, 15, corVerdeEscuro)
	p.circulo(192, 279, 4, corBranco)
	p.circulo(250, 279, 4, corBranco)

	titulo := "Acabei de avistar!"
	f := p.face(negritoItalico, p.tamanhoParaLargura(negritoItalico, titulo, 640, 90))
	p.textoCentralizado(f, titulo, 675, 284, corBranco)
	p.retangulo(368, 306, 935, 311, 2.5, color.RGBA{190, 214, 130, 255})
}

func (p *pintor) rodape() {
	p.onda(corVerdeMedio, 1090, 1066, 1124, 1096)
	p.onda(corVerdeEscuro, 1128, 1102, 1152, 1124)

	p.circulo(1032, 1148, 40, corVerdeMedio)
	p.circulo(1020, 1138, 20, corVerdeClaro)
	p.retangulo(1024, 1170, 1040, 1225, 4, color.RGBA{50, 85, 40, 255})
	p.circulo(1142, 1118, 50, corVerdeMedio)
	p.circulo(1116, 1142, 34, corVerdeMedio)
	p.circulo(1126, 1104, 22, corVerdeClaro)
	p.retangulo(1134, 1150, 1152, 1225, 4, color.RGBA{50, 85, 40, 255})
	p.elipse(1100, 1335, 330, 150, corVerdeClaro)
	p.elipse(960, 1345, 220, 110, corVerdeMedio)

	p.folha(78, 1272, 118, 1160, 34, corVerdeClaro, corVerdeEscuro)
	p.folha(78, 1272, 34, 1192, 26, corVerdeLima, corVerdeEscuro)
	p.folha(78, 1272, 60, 1210, 18, corVerdeMedio, nil)

	linha1 := "Vamos juntos registrar mais avistamentos"
	tam := p.tamanhoParaLargura(italico, linha1, 720, 40)
	fi := p.face(italico, tam)
	fb := p.face(negritoItalico, tam)
	p.texto(fi, linha1, 160, 1190, corCreme)
	parte := "e ajudar a mapear a "
	p.texto(fi, parte, 160, 1242, corCreme)
	p.texto(fb, "biodiversidade!", 160+larguraTexto(fi, parte), 1242, corVerdeLima)
}

func (p *pintor) quadroFoto(dados []byte) {
	for i := 7; i >= 1; i-- {
		d := float64(i * 2)
		p.retangulo(36-d, 350-d+10, 664+d, 1065+d+10, 34+d, corSombra)
	}
	p.retangulo(36, 350, 664, 1065, 34, corBranco)
	p.foto(dados, image.Rect(48, 362, 652, 1053), 24)
}

func (p *pintor) foto(dados []byte, dest image.Rectangle, raio float64) {
	var origem image.Image
	if len(dados) > 0 {
		if img, _, err := image.Decode(bytes.NewReader(dados)); err == nil && !img.Bounds().Empty() {
			origem = img
		}
	}
	if origem == nil {
		p.retangulo(float64(dest.Min.X), float64(dest.Min.Y), float64(dest.Max.X), float64(dest.Max.Y), raio, color.RGBA{40, 120, 80, 255})
		p.patinha(float64(dest.Min.X+dest.Max.X)/2, float64(dest.Min.Y+dest.Max.Y)/2, 260, color.RGBA{110, 175, 130, 255})
		return
	}
	dw, dh := dest.Dx(), dest.Dy()
	escalada := image.NewRGBA(image.Rect(0, 0, dw, dh))
	xdraw.CatmullRom.Scale(escalada, escalada.Bounds(), origem, recorteCentral(origem.Bounds(), dw, dh), xdraw.Src, nil)

	mascara := image.NewAlpha(escalada.Bounds())
	r := vector.NewRasterizer(dw, dh)
	trajetoRetanguloArredondado(0, 0, float64(dw), float64(dh), raio)(r, 0, 0)
	r.Draw(mascara, mascara.Bounds(), image.Opaque, image.Point{})
	draw.DrawMask(p.tela, dest, escalada, image.Point{}, mascara, image.Point{}, draw.Over)
}

func recorteCentral(b image.Rectangle, dw, dh int) image.Rectangle {
	sw, sh := b.Dx(), b.Dy()
	if sw*dh > dw*sh {
		cw := sh * dw / dh
		x0 := b.Min.X + (sw-cw)/2
		return image.Rect(x0, b.Min.Y, x0+cw, b.Max.Y)
	}
	ch := sw * dh / dw
	y0 := b.Min.Y + (sh-ch)/2
	return image.Rect(b.Min.X, y0, b.Max.X, y0+ch)
}

func (p *pintor) painel(c Cartao) {
	const (
		x0       = 692.0
		x1       = 1172.0
		iconeX   = 765.0
		textoX   = 838
		largTxto = 312
	)
	alturas := []float64{250, 215, 184}
	topo := 375.0
	const folga = 18.0
	var centros [3]float64
	var fundos [3][2]float64
	y := topo
	for i, h := range alturas {
		p.retangulo(x0, y, x1, y+h, 38, corCartao)
		fundos[i] = [2]float64{y, y + h}
		centros[i] = y + h/2
		y += h + folga
	}

	p.patinha(iconeX, centros[0], 92, corVerdeEscuro)
	p.alfinete(iconeX, centros[1], 26, corVerdeEscuro, corCartao)
	p.relogio(iconeX, centros[2], 38, corVerdeEscuro, corCartao)

	nome := p.bloco(negrito, c.NomePopular, 54, 30, largTxto, 2, true)
	sci := p.bloco(italico, c.NomeCientifico, 30, 22, largTxto, 2, false)
	rotulo1 := p.bloco(regular, "Animal avistado:", 30, 30, largTxto, 1, true)
	p.blocos(textoX, fundos[0], corTextoSuave, corTexto, rotulo1, nome, sci)

	rotulo2 := p.bloco(regular, "Local de referência:", 30, 26, largTxto, 1, true)
	local := p.bloco(negrito, c.Local, 36, 24, largTxto, 3, true)
	p.blocos(textoX, fundos[1], corTextoSuave, corTexto, rotulo2, local)

	rotulo3 := p.bloco(regular, "Horário:", 30, 30, largTxto, 1, true)
	hora := p.bloco(negrito, c.Horario, 46, 26, largTxto, 1, true)
	p.blocos(textoX, fundos[2], corTextoSuave, corTexto, rotulo3, hora)
}

type blocoTexto struct {
	face   font.Face
	tam    float64
	linhas []string
}

func (b blocoTexto) altura() int { return int(b.tam*1.22) * len(b.linhas) }

func (p *pintor) bloco(e estilo, texto string, max, min float64, larg, maxLinhas int, umaLinha bool) blocoTexto {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return blocoTexto{}
	}
	if umaLinha {
		for tam := max; tam >= min && tam >= max*0.75; tam -= 2 {
			f := p.face(e, tam)
			if larguraTexto(f, texto) <= larg {
				return blocoTexto{face: f, tam: tam, linhas: []string{texto}}
			}
		}
	}
	var f font.Face
	var linhas []string
	tam := max
	for {
		f = p.face(e, tam)
		linhas = quebrar(f, texto, larg)
		if len(linhas) <= maxLinhas || tam <= min {
			break
		}
		tam -= 2
		if tam < min {
			tam = min
		}
	}
	if len(linhas) > maxLinhas {
		linhas = linhas[:maxLinhas]
		linhas[maxLinhas-1] = abreviar(f, linhas[maxLinhas-1]+" …", larg)
	}
	return blocoTexto{face: f, tam: tam, linhas: linhas}
}

func (p *pintor) blocos(x int, faixa [2]float64, corRotulo, corValor color.Color, rotulo blocoTexto, valores ...blocoTexto) {
	total := rotulo.altura() + 6
	for _, v := range valores {
		total += v.altura()
	}
	topo := int(faixa[0]) + (int(faixa[1]-faixa[0])-total)/2
	desenhar := func(b blocoTexto, cor color.Color) {
		lh := int(b.tam * 1.22)
		for _, l := range b.linhas {
			p.texto(b.face, l, x, topo+int(b.tam*0.95), cor)
			topo += lh
		}
	}
	desenhar(rotulo, corRotulo)
	topo += 6
	for _, v := range valores {
		desenhar(v, corValor)
	}
}

type pedacoTexto struct {
	texto  string
	colado bool
}

func pedacosDe(texto string) []pedacoTexto {
	var saida []pedacoTexto
	for _, palavra := range strings.Fields(texto) {
		for i, parte := range dividirNoHifen(palavra) {
			saida = append(saida, pedacoTexto{texto: parte, colado: i > 0})
		}
	}
	return saida
}

func dividirNoHifen(palavra string) []string {
	var partes []string
	letras := []rune(palavra)
	inicio := 0
	for i, r := range letras {
		if r == '-' && i < len(letras)-1 {
			partes = append(partes, string(letras[inicio:i+1]))
			inicio = i + 1
		}
	}
	return append(partes, string(letras[inicio:]))
}

func quebrar(f font.Face, texto string, larg int) []string {
	var linhas []string
	atual := ""
	for _, pc := range pedacosDe(texto) {
		partes := []string{pc.texto}
		if larguraTexto(f, pc.texto) > larg {
			partes = partirPalavra(f, pc.texto, larg)
		}
		for i, parte := range partes {
			if atual == "" {
				atual = parte
				continue
			}
			sep := " "
			if pc.colado || i > 0 {
				sep = ""
			}
			if i == 0 && larguraTexto(f, atual+sep+parte) <= larg {
				atual += sep + parte
				continue
			}
			linhas = append(linhas, atual)
			atual = parte
		}
	}
	if atual != "" {
		linhas = append(linhas, atual)
	}
	return linhas
}

func partirPalavra(f font.Face, palavra string, larg int) []string {
	var partes []string
	atual := ""
	for _, r := range palavra {
		if atual != "" && larguraTexto(f, atual+string(r)) > larg {
			partes = append(partes, atual)
			atual = ""
		}
		atual += string(r)
	}
	if atual != "" {
		partes = append(partes, atual)
	}
	return partes
}

func abreviar(f font.Face, linha string, larg int) string {
	corpo := []rune(strings.TrimSuffix(strings.TrimSpace(linha), "…"))
	corpo = []rune(strings.TrimSpace(string(corpo)))
	for len(corpo) > 0 && larguraTexto(f, string(corpo)+"…") > larg {
		corpo = corpo[:len(corpo)-1]
	}
	return strings.TrimSpace(string(corpo)) + "…"
}

func larguraTexto(f font.Face, s string) int {
	return font.MeasureString(f, s).Ceil()
}

func (p *pintor) tamanhoParaLargura(e estilo, texto string, larg int, max float64) float64 {
	for tam := max; tam > 10; tam -= 1 {
		if larguraTexto(p.face(e, tam), texto) <= larg {
			return tam
		}
	}
	return 10
}

func (p *pintor) texto(f font.Face, s string, x, y int, cor color.Color) {
	d := font.Drawer{Dst: p.tela, Src: image.NewUniform(cor), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func (p *pintor) textoCentralizado(f font.Face, s string, cx, y int, cor color.Color) {
	p.texto(f, s, cx-larguraTexto(f, s)/2, y, cor)
}

func (p *pintor) patinha(cx, cy, tam float64, cor color.Color) {
	p.elipse(cx, cy+tam*0.17, tam*0.30, tam*0.24, cor)
	p.elipse(cx-tam*0.37, cy-tam*0.04, tam*0.11, tam*0.15, cor)
	p.elipse(cx-tam*0.14, cy-tam*0.29, tam*0.12, tam*0.16, cor)
	p.elipse(cx+tam*0.14, cy-tam*0.29, tam*0.12, tam*0.16, cor)
	p.elipse(cx+tam*0.37, cy-tam*0.04, tam*0.11, tam*0.15, cor)
}

func (p *pintor) alfinete(cx, cy, r float64, cor, furo color.Color) {
	cy -= r * 0.525
	p.circulo(cx, cy, r, cor)
	p.poligono(cor, [2]float64{cx - r*0.88, cy + r*0.48}, [2]float64{cx + r*0.88, cy + r*0.48}, [2]float64{cx, cy + r*2.05})
	p.circulo(cx, cy, r*0.45, furo)
}

func (p *pintor) relogio(cx, cy, r float64, cor, fundo color.Color) {
	p.circulo(cx, cy, r, cor)
	p.circulo(cx, cy, r*0.82, fundo)
	p.linha(cx, cy, cx, cy-r*0.52, r*0.13, cor)
	p.linha(cx, cy, cx+r*0.36, cy+r*0.22, r*0.13, cor)
}
