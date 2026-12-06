/**
 * Tela testada: src/screens/userPage/informacao/index.js
 *
 * Critérios de aceitação cobertos:
 *   CA1. Enquanto busca os animais na API, exibe indicador e texto de carregamento.
 *   CA2. Exibe no máximo 5 animais por página e mostra os controles de paginação
 *        quando há mais de 5 itens.
 *   CA3. Os botões "Próxima página" e "Página anterior" alternam os itens exibidos.
 *   CA4. Com 5 ou menos animais, os controles de paginação não são exibidos.
 *   CA5. A busca filtra por nome ou espécie (sem diferenciar maiúsculas/minúsculas)
 *        e retorna para a página 1.
 *   CA6. Quando nenhum animal corresponde à busca, exibe "Nenhum animal encontrado.".
 *   CA7. Tocar em um card navega para "animalDetalhe" passando id e resumo do animal.
 *   CA8. Em falha da API, exibe erro e o botão "Tentar Novamente" recarrega a lista.
 *
 */

import { render, screen, fireEvent } from '@testing-library/react-native';

import Informacao from '../src/screens/userPage/informacao';
import { listarAnimais } from '../services/API';

const mockNavigate = jest.fn();

jest.mock('@react-navigation/native', () => ({
  useNavigation: () => ({ navigate: mockNavigate }),
}));

jest.mock('react-native-safe-area-context', () => {
  const { View } = require('react-native');
  return { SafeAreaView: View };
});

jest.mock('@expo/vector-icons', () => {
  const React = require('react');
  const { Text } = require('react-native');
  const Icone = ({ name }) => React.createElement(Text, null, `icon:${name}`);
  return { Feather: Icone };
});

jest.mock('../services/API', () => ({
  listarAnimais: jest.fn(),
}));

const criarAnimal = (id, nome, especie) => ({
  id,
  nome_popular: nome,
  especie,
  breve_descricao: `Descrição de ${nome}`,
  imagem_url: `https://exemplo.com/animal-${id}.jpg`,
});

const seteAnimais = [
  criarAnimal(1, 'Bicho-preguiça', 'Bradypus variegatus'),
  criarAnimal(2, 'Coruja-buraqueira', 'Athene cunicularia'),
  criarAnimal(3, 'Cágado-de-barbicha', 'Phrynops geoffroanus'),
  criarAnimal(4, 'Sagui-de-tufo-branco', 'Callithrix jacchus'),
  criarAnimal(5, 'Teiú-comum', 'Salvator merianae'),
  criarAnimal(6, 'Capivara', 'Hydrochoerus hydrochaeris'),
  criarAnimal(7, 'Carcará', 'Caracara plancus'),
];

beforeEach(() => {
  jest.clearAllMocks();
  jest.spyOn(console, 'error').mockImplementation(() => {});
});

afterEach(() => {
  jest.restoreAllMocks();
});

describe('RF15 - Enciclopédia com Paginação e Busca', () => {
  // TC-01 | CA1
  test('TC-01: exibe estado de carregamento enquanto aguarda a API', () => {
    listarAnimais.mockReturnValue(new Promise(() => {}));

    render(<Informacao />);

    expect(screen.getByText('ENCICLOPÉDIA')).toBeTruthy();
    expect(screen.getByText('Carregando animais...')).toBeTruthy();
  });

  // TC-02 | CA2
  test('TC-02: exibe no máximo 5 animais na página 1 e mostra paginação', async () => {
    listarAnimais.mockResolvedValue(seteAnimais);

    render(<Informacao />);

    expect(await screen.findByText('Bicho-preguiça')).toBeTruthy();
    expect(screen.getByText('Teiú-comum')).toBeTruthy();
    expect(screen.queryByText('Capivara')).toBeNull();
    expect(screen.queryByText('Carcará')).toBeNull();
    expect(screen.getByText('Página 1 de 2')).toBeTruthy();
  });

  // TC-03 | CA3
  test('TC-03: navega para a próxima página e retorna para a página anterior', async () => {
    listarAnimais.mockResolvedValue(seteAnimais);

    render(<Informacao />);
    await screen.findByText('Bicho-preguiça');

    fireEvent.press(screen.getByLabelText('Próxima página'));

    expect(screen.getByText('Página 2 de 2')).toBeTruthy();
    expect(screen.getByText('Capivara')).toBeTruthy();
    expect(screen.getByText('Carcará')).toBeTruthy();
    expect(screen.queryByText('Bicho-preguiça')).toBeNull();

    fireEvent.press(screen.getByLabelText('Página anterior'));

    expect(screen.getByText('Página 1 de 2')).toBeTruthy();
    expect(screen.getByText('Bicho-preguiça')).toBeTruthy();
    expect(screen.queryByText('Capivara')).toBeNull();
  });

  // TC-04 | CA4
  test('TC-04: oculta controles de paginação quando há até 5 animais', async () => {
    listarAnimais.mockResolvedValue(seteAnimais.slice(0, 5));

    render(<Informacao />);

    expect(await screen.findByText('Teiú-comum')).toBeTruthy();
    expect(screen.queryByText(/Página \d+ de \d+/)).toBeNull();
  });

  // TC-05 | CA5
  test('TC-05: filtra por nome ou espécie e volta automaticamente para a página 1', async () => {
    listarAnimais.mockResolvedValue(seteAnimais);

    render(<Informacao />);
    await screen.findByText('Bicho-preguiça');

    fireEvent.press(screen.getByLabelText('Próxima página'));
    expect(screen.getByText('Página 2 de 2')).toBeTruthy();

    fireEvent.changeText(
      screen.getByPlaceholderText('Busca por nome ou espécie...'),
      'athene'
    );

    expect(screen.getByText('Coruja-buraqueira')).toBeTruthy();
    expect(screen.queryByText('Capivara')).toBeNull();
    expect(screen.queryByText(/Página \d+ de \d+/)).toBeNull();
  });

  // TC-06 | CA6
  test('TC-06: exibe mensagem de lista vazia quando a busca não encontra resultados', async () => {
    listarAnimais.mockResolvedValue(seteAnimais);

    render(<Informacao />);
    await screen.findByText('Bicho-preguiça');

    fireEvent.changeText(
      screen.getByPlaceholderText('Busca por nome ou espécie...'),
      'elefante'
    );

    expect(screen.getByText('Nenhum animal encontrado.')).toBeTruthy();
  });

  // TC-07 | CA7
  test('TC-07: tocar em um card navega para "animalDetalhe" com id e resumo', async () => {
    listarAnimais.mockResolvedValue(seteAnimais);

    render(<Informacao />);
    fireEvent.press(await screen.findByText('Bicho-preguiça'));

    expect(mockNavigate).toHaveBeenCalledWith('animalDetalhe', {
      id: 1,
      resumo: seteAnimais[0],
    });
  });

  // TC-08 | CA8
  test('TC-08: em erro da API, exibe mensagem e "Tentar Novamente" recarrega os animais', async () => {
    listarAnimais
      .mockRejectedValueOnce(new Error('Erro de servidor'))
      .mockResolvedValueOnce(seteAnimais.slice(0, 2));

    render(<Informacao />);

    expect(await screen.findByText('Não foi possível carregar os animais.')).toBeTruthy();
    fireEvent.press(screen.getByText('Tentar Novamente'));

    expect(await screen.findByText('Bicho-preguiça')).toBeTruthy();
    expect(listarAnimais).toHaveBeenCalledTimes(2);
  });
});