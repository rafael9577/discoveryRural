package compartilhar

import (
	"context"
	"errors"
	"testing"
	"time"

	"discoveryrural/internal/animal"
	"discoveryrural/internal/avistamento"
	"discoveryrural/internal/falha"
)

type avistamentosFalsos map[int]*avistamento.Avistamento

func (a avistamentosFalsos) Buscar(_ context.Context, id int) (*avistamento.Avistamento, error) {
	v, ok := a[id]
	if !ok {
		return nil, falha.NaoEncontrado("Avistamento não encontrado")
	}
	return v, nil
}

type animaisFalsos struct {
	animais map[int]*animal.Animal
	fotos   map[int][]byte
	erroImg error
}

func (a animaisFalsos) Buscar(_ context.Context, id int) (*animal.Animal, error) {
	v, ok := a.animais[id]
	if !ok {
		return nil, falha.NaoEncontrado("Animal não encontrado")
	}
	return v, nil
}

func (a animaisFalsos) Imagem(_ context.Context, id int) ([]byte, error) {
	if a.erroImg != nil {
		return nil, a.erroImg
	}
	f, ok := a.fotos[id]
	if !ok {
		return nil, falha.NaoEncontrado("Imagem não encontrada")
	}
	return f, nil
}

type renderizadorFalso struct {
	recebido Cartao
	chamadas int
	erro     error
}

func (r *renderizadorFalso) Renderizar(c Cartao) ([]byte, error) {
	r.chamadas++
	r.recebido = c
	return []byte("jpeg"), r.erro
}

var brt = time.FixedZone("BRT", -3*3600)

func novoCenario() (*Servico, *renderizadorFalso, animaisFalsos) {
	av := avistamentosFalsos{
		1: {ID: 1, AnimalID: 7, Latitude: -8.0173, Longitude: -34.9521, LocalNome: "  Bosque da UFRPE ", DataHora: "2026-11-21 18:42:10"},
		2: {ID: 2, AnimalID: 7, Latitude: -8.0173, Longitude: -34.9521, DataHora: "2026-11-21 10:05:00"},
		3: {ID: 3, AnimalID: 99, DataHora: "2026-11-21 10:05:00"},
		4: {ID: 4, AnimalID: 8, DataHora: "lixo"},
	}
	an := animaisFalsos{
		animais: map[int]*animal.Animal{
			7: {ID: 7, NomePopular: " Capivara ", NomeCientifico: "Hydrochoerus hydrochaeris"},
			8: {ID: 8, NomePopular: "Sapo-cururu"},
		},
		fotos: map[int][]byte{7: []byte("foto-capivara")},
	}
	r := &renderizadorFalso{}
	return NovoServico(av, an, r, brt), r, an
}

func TestFormatarHorario(t *testing.T) {
	casos := []struct{ entrada, quer string }{
		{"2026-11-21 18:42:05", "15h42"},
		{"2026-11-21 10:05:00", "7h05"},
		{"2026-11-21T18:42:05Z", "15h42"},
		{"2026-11-21T18:42:05.123Z", "15h42"},
		{"2026-11-21 02:30:00", "23h30"},
		{"", horarioIndisponivel},
		{"ontem", horarioIndisponivel},
	}
	for _, c := range casos {
		if got := formatarHorario(c.entrada, brt); got != c.quer {
			t.Errorf("formatarHorario(%q) = %q, esperado %q", c.entrada, got, c.quer)
		}
	}
}

func TestGerarImagemMontaOCartao(t *testing.T) {
	s, r, _ := novoCenario()
	dados, err := s.GerarImagem(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if string(dados) != "jpeg" {
		t.Fatalf("o serviço deve devolver os bytes do renderizador, veio %q", dados)
	}
	quer := Cartao{
		NomePopular:    "Capivara",
		NomeCientifico: "Hydrochoerus hydrochaeris",
		Local:          "Bosque da UFRPE",
		Horario:        "15h42",
		Foto:           []byte("foto-capivara"),
	}
	got := r.recebido
	if got.NomePopular != quer.NomePopular || got.NomeCientifico != quer.NomeCientifico ||
		got.Local != quer.Local || got.Horario != quer.Horario || string(got.Foto) != string(quer.Foto) {
		t.Fatalf("cartão %+v, esperado %+v", got, quer)
	}
}

func TestLocalSemNomeUsaCoordenadas(t *testing.T) {
	s, r, _ := novoCenario()
	if _, err := s.GerarImagem(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	if r.recebido.Local != "-8.01730, -34.95210" {
		t.Fatalf("local %q", r.recebido.Local)
	}
}

func TestHorarioInvalidoNaoQuebra(t *testing.T) {
	s, r, _ := novoCenario()
	if _, err := s.GerarImagem(context.Background(), 4); err != nil {
		t.Fatal(err)
	}
	if r.recebido.Horario != horarioIndisponivel {
		t.Fatalf("horário %q", r.recebido.Horario)
	}
	if r.recebido.Foto != nil {
		t.Fatalf("animal sem foto deveria seguir com Foto nula")
	}
}

func TestAvistamentoInexistente(t *testing.T) {
	s, r, _ := novoCenario()
	_, err := s.GerarImagem(context.Background(), 50)
	if !falha.EhTipo(err, falha.TipoNaoEncontrado) {
		t.Fatalf("esperava 404, veio %v", err)
	}
	if r.chamadas != 0 {
		t.Fatal("não deveria renderizar")
	}
}

func TestAnimalInexistente(t *testing.T) {
	s, _, _ := novoCenario()
	_, err := s.GerarImagem(context.Background(), 3)
	if !falha.EhTipo(err, falha.TipoNaoEncontrado) {
		t.Fatalf("esperava 404, veio %v", err)
	}
}

func TestFalhaInternaAoLerFotoEhPropagada(t *testing.T) {
	s, _, an := novoCenario()
	an.erroImg = falha.Interno("Erro ao consultar imagem", errors.New("banco fora"))
	s.animais = an
	_, err := s.GerarImagem(context.Background(), 1)
	if !falha.EhTipo(err, falha.TipoInterno) {
		t.Fatalf("esperava 500, veio %v", err)
	}
}

func TestFalhaDoRenderizadorViraErroInterno(t *testing.T) {
	s, r, _ := novoCenario()
	r.erro = errors.New("falha de desenho")
	_, err := s.GerarImagem(context.Background(), 1)
	if !falha.EhTipo(err, falha.TipoInterno) {
		t.Fatalf("esperava 500, veio %v", err)
	}
}

func TestContextoCanceladoComVagasOcupadas(t *testing.T) {
	s, r, _ := novoCenario()
	for i := 0; i < cap(s.vagas); i++ {
		s.vagas <- struct{}{}
	}
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	_, err := s.GerarImagem(ctx, 1)
	if !falha.EhTipo(err, falha.TipoInterno) {
		t.Fatalf("esperava falha interna, veio %v", err)
	}
	if r.chamadas != 0 {
		t.Fatal("não deveria renderizar sem vaga")
	}
}

func TestVagaEhLiberadaAposRenderizar(t *testing.T) {
	s, _, _ := novoCenario()
	for i := 0; i < cap(s.vagas)*3; i++ {
		if _, err := s.GerarImagem(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.vagas) != 0 {
		t.Fatalf("%d vagas ainda ocupadas", len(s.vagas))
	}
}

func TestFusoNuloUsaUTC(t *testing.T) {
	s := NovoServico(avistamentosFalsos{}, animaisFalsos{}, &renderizadorFalso{}, nil)
	if s.fuso != time.UTC {
		t.Fatal("fuso padrão deveria ser UTC")
	}
}
