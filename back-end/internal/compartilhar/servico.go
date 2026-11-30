package compartilhar

import (
	"context"
	"fmt"
	"strings"
	"time"

	"discoveryrural/internal/animal"
	"discoveryrural/internal/avistamento"
	"discoveryrural/internal/falha"
)

const (
	renderizacoesSimultaneas = 2
	horarioIndisponivel      = "Não informado"
)

var layoutsDataHora = []string{
	"2006-01-02 15:04:05",
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
}

type BuscadorAvistamento interface {
	Buscar(ctx context.Context, id int) (*avistamento.Avistamento, error)
}

type BuscadorAnimal interface {
	Buscar(ctx context.Context, id int) (*animal.Animal, error)
	Imagem(ctx context.Context, id int) ([]byte, error)
}

type Renderizador interface {
	Renderizar(c Cartao) ([]byte, error)
}

type Servico struct {
	avistamentos BuscadorAvistamento
	animais      BuscadorAnimal
	renderizador Renderizador
	fuso         *time.Location
	vagas        chan struct{}
}

func NovoServico(av BuscadorAvistamento, an BuscadorAnimal, r Renderizador, fuso *time.Location) *Servico {
	if fuso == nil {
		fuso = time.UTC
	}
	return &Servico{
		avistamentos: av,
		animais:      an,
		renderizador: r,
		fuso:         fuso,
		vagas:        make(chan struct{}, renderizacoesSimultaneas),
	}
}

func (s *Servico) GerarImagem(ctx context.Context, avistamentoID int) ([]byte, error) {
	av, err := s.avistamentos.Buscar(ctx, avistamentoID)
	if err != nil {
		return nil, err
	}
	an, err := s.animais.Buscar(ctx, av.AnimalID)
	if err != nil {
		return nil, err
	}
	foto, err := s.animais.Imagem(ctx, av.AnimalID)
	if err != nil && !falha.EhTipo(err, falha.TipoNaoEncontrado) {
		return nil, err
	}

	cartao := Cartao{
		NomePopular:    strings.TrimSpace(an.NomePopular),
		NomeCientifico: strings.TrimSpace(an.NomeCientifico),
		Local:          descreverLocal(av),
		Horario:        formatarHorario(av.DataHora, s.fuso),
		Foto:           foto,
	}

	select {
	case s.vagas <- struct{}{}:
		defer func() { <-s.vagas }()
	case <-ctx.Done():
		return nil, falha.Interno("Requisição cancelada", ctx.Err())
	}

	dados, err := s.renderizador.Renderizar(cartao)
	if err != nil {
		return nil, falha.Interno("Erro ao gerar a imagem de compartilhamento", err)
	}
	return dados, nil
}

func descreverLocal(av *avistamento.Avistamento) string {
	if local := strings.TrimSpace(av.LocalNome); local != "" {
		return local
	}
	return fmt.Sprintf("%.5f, %.5f", av.Latitude, av.Longitude)
}

func formatarHorario(dataHora string, fuso *time.Location) string {
	dataHora = strings.TrimSpace(dataHora)
	for _, layout := range layoutsDataHora {
		t, err := time.ParseInLocation(layout, dataHora, time.UTC)
		if err == nil {
			local := t.In(fuso)
			return fmt.Sprintf("%dh%02d", local.Hour(), local.Minute())
		}
	}
	return horarioIndisponivel
}
