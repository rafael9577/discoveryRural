/**
 * Tela testada: src/screens/userPage/avistamento/index.js
 *
 * Critérios de aceitação cobertos:
 *   CA1. Carrega a lista de animais da API; em caso de falha, exibe mensagem de erro
 *        que permite tentar novamente.
 *   CA2. Impede o envio sem animal selecionado ou sem localização marcada.
 *   CA3. Permite marcar e confirmar uma coordenada dentro da UFRPE Sede no modal do mapa.
 *   CA4. Bloqueia a confirmação de coordenadas fora do polígono da UFRPE Sede e atualiza
 *        o selo de status no mapa.
 *   CA5. Ao arrastar o mapa para fora dos limites da câmera, puxa a câmera de volta.
 *   CA6. Com animal e coordenada válidos, envia o avistamento para a API, exibe sucesso e volta.
 *   CA7. Exibe mensagens de erro adequadas em falha de rede ou erro retornado pela API.
 *   CA8. Se o GPS retornar coordenada fora da UFRPE, o mapa abre centralizado no campus.
 *
 */

import { Alert } from 'react-native';
import { render, screen, fireEvent, waitFor, act } from '@testing-library/react-native';
import * as Location from 'expo-location';

import Avistamento from '../src/screens/userPage/avistamento';
import { listarAnimais, registrarAvistamento } from '../services/API';
import { CENTRO_UFRPE } from '../src/utils/ufrpeLimites';

const mockGoBack = jest.fn();
const mockSetMapBoundaries = jest.fn();
const mockAnimateToRegion = jest.fn();
let ultimoMapProps = null;

jest.mock('@react-navigation/native', () => ({
  useNavigation: () => ({ goBack: mockGoBack }),
}));

jest.mock('react-native-safe-area-context', () => {
  const { View } = require('react-native');
  return { SafeAreaView: View };
});

jest.mock('@expo/vector-icons', () => {
  const React = require('react');
  const { Text } = require('react-native');
  const Icone = ({ name }) => React.createElement(Text, null, `icon:${name}`);
  return { Ionicons: Icone };
});

jest.mock('expo-location', () => ({
  requestForegroundPermissionsAsync: jest.fn(),
  getCurrentPositionAsync: jest.fn(),
}));

jest.mock('react-native-maps', () => {
  const React = require('react');
  const { View } = require('react-native');
  const MapView = React.forwardRef((props, ref) => {
    ultimoMapProps = props;
    React.useImperativeHandle(ref, () => ({
      setMapBoundaries: mockSetMapBoundaries,
      animateToRegion: mockAnimateToRegion,
    }));
    return React.createElement(View, { testID: 'map-view' }, props.children);
  });
  const Polygon = () => null;
  return { __esModule: true, default: MapView, Polygon, PROVIDER_GOOGLE: 'google' };
});

jest.mock('../services/API', () => ({
  listarAnimais: jest.fn(),
  registrarAvistamento: jest.fn(),
}));

const animaisMock = [
  { id: 1, nome_popular: 'Bicho-preguiça' },
  { id: 2, nome_popular: 'Coruja-buraqueira' },
];

beforeEach(() => {
  jest.clearAllMocks();
  ultimoMapProps = null;
  listarAnimais.mockResolvedValue(animaisMock);
  Location.requestForegroundPermissionsAsync.mockResolvedValue({ status: 'denied' });
  jest.spyOn(Alert, 'alert').mockImplementation(() => {});
  jest.spyOn(console, 'error').mockImplementation(() => {});
});

afterEach(() => {
  jest.restoreAllMocks();
});

describe('RF14 - Registro de Avistamento com Restrição Geográfica', () => {
  // TC-01 | CA1
  test('TC-01: carrega e exibe os animais disponíveis para seleção', async () => {
    render(<Avistamento />);

    expect(await screen.findByText('Bicho-preguiça')).toBeTruthy();
    expect(screen.getByText('Coruja-buraqueira')).toBeTruthy();
    expect(await screen.findByText('Marcar Localização')).toBeTruthy();
  });

  // TC-02 | CA1
  test('TC-02: em erro ao carregar animais, exibe mensagem e permite recarregar ao tocar', async () => {
    listarAnimais
      .mockRejectedValueOnce(new Error('Falha na API'))
      .mockResolvedValueOnce(animaisMock);

    render(<Avistamento />);

    const botaoErro = await screen.findByText(
      'Não foi possível carregar os animais. Toque para tentar de novo.'
    );
    fireEvent.press(botaoErro);

    expect(await screen.findByText('Bicho-preguiça')).toBeTruthy();
    expect(listarAnimais).toHaveBeenCalledTimes(2);
  });

  // TC-03 | CA2
  test('TC-03: impede gravar ocorrência sem animal selecionado ou sem localização', async () => {
    render(<Avistamento />);
    await screen.findByText('Marcar Localização');

    fireEvent.press(screen.getByText('Gravar Ocorrência'));

    expect(Alert.alert).toHaveBeenCalledWith('Atenção', 'Escolha o animal e marque o local.');
    expect(registrarAvistamento).not.toHaveBeenCalled();
  });

  // TC-04 | CA3
  test('TC-04: confirma coordenada dentro da UFRPE Sede e exibe no formulário', async () => {
    render(<Avistamento />);
    fireEvent.press(await screen.findByText('Marcar Localização'));

    expect(screen.getByText('Dentro da UFRPE Sede')).toBeTruthy();

    fireEvent.press(screen.getByText('Confirmar Local'));

    expect(screen.getByText('Ajustar no Mapa')).toBeTruthy();
    expect(
      screen.getByText(
        `Lat: ${CENTRO_UFRPE.latitude.toFixed(5)} \nLon: ${CENTRO_UFRPE.longitude.toFixed(5)}`
      )
    ).toBeTruthy();
  });

  // TC-05 | CA4
  test('TC-05: bloqueia confirmação quando o marcador é movido para fora da UFRPE Sede', async () => {
    render(<Avistamento />);
    fireEvent.press(await screen.findByText('Marcar Localização'));

    act(() => {
      ultimoMapProps.onRegionChange({
        latitude: -8.0631,
        longitude: -34.8711,
        latitudeDelta: 0.005,
        longitudeDelta: 0.005,
      });
    });

    expect(screen.getByText('Fora dos limites da UFRPE Sede')).toBeTruthy();

    fireEvent.press(screen.getByText('Confirmar Local'));

    expect(Alert.alert).toHaveBeenCalledWith(
      'Fora da UFRPE Sede',
      'Mova o marcador para dentro da área delimitada do campus antes de confirmar.'
    );
    expect(screen.getByText('Nenhum local marcado')).toBeTruthy();
  });

  // TC-06 | CA5
  test('TC-06: puxa a câmera de volta quando o usuário arrasta além dos limites permitidos', async () => {
    render(<Avistamento />);
    fireEvent.press(await screen.findByText('Marcar Localização'));

    act(() => {
      ultimoMapProps.onRegionChangeComplete({
        latitude: -8.0631,
        longitude: -34.8711,
        latitudeDelta: 0.005,
        longitudeDelta: 0.005,
      });
    });

    expect(mockAnimateToRegion).toHaveBeenCalledTimes(1);
  });

  // TC-07 | CA6
  test('TC-07: registra avistamento válido na API, exibe alerta de sucesso e volta', async () => {
    registrarAvistamento.mockResolvedValue({ id: 42 });

    render(<Avistamento />);
    fireEvent.press(await screen.findByText('Bicho-preguiça'));
    fireEvent.changeText(
      screen.getByPlaceholderText('Local ou descrição (até 120 caracteres)...'),
      '  Próximo ao CEAGRI  '
    );

    fireEvent.press(await screen.findByText('Marcar Localização'));
    fireEvent.press(screen.getByText('Confirmar Local'));
    fireEvent.press(screen.getByText('Gravar Ocorrência'));

    await waitFor(() => {
      expect(mockGoBack).toHaveBeenCalledTimes(1);
    });

    expect(registrarAvistamento).toHaveBeenCalledWith({
      animal_id: 1,
      latitude: CENTRO_UFRPE.latitude,
      longitude: CENTRO_UFRPE.longitude,
      local_nome: 'Próximo ao CEAGRI',
    });
    expect(Alert.alert).toHaveBeenCalledWith(
      'Sucesso',
      'Avistamento registrado! Ele já aparece no mapa.'
    );
  });

  // TC-08 | CA7
  test('TC-08: exibe mensagem amigável quando há falha de rede ao registrar avistamento', async () => {
    registrarAvistamento.mockRejectedValue(new Error('Network request failed'));

    render(<Avistamento />);
    fireEvent.press(await screen.findByText('Bicho-preguiça'));
    fireEvent.press(await screen.findByText('Marcar Localização'));
    fireEvent.press(screen.getByText('Confirmar Local'));
    fireEvent.press(screen.getByText('Gravar Ocorrência'));

    await waitFor(() => {
      expect(Alert.alert).toHaveBeenCalledWith(
        'Não foi possível registrar',
        'Sem conexão com o servidor. Verifique a internet e tente de novo.'
      );
    });
    expect(mockGoBack).not.toHaveBeenCalled();
  });

  // TC-09 | CA8
  test('TC-09: ignora GPS fora da UFRPE e abre o mapa centralizado no campus', async () => {
    Location.requestForegroundPermissionsAsync.mockResolvedValue({ status: 'granted' });
    Location.getCurrentPositionAsync.mockResolvedValue({
      coords: { latitude: -8.0631, longitude: -34.8711 },
    });

    render(<Avistamento />);
    fireEvent.press(await screen.findByText('Marcar Localização'));

    expect(screen.getByText('Dentro da UFRPE Sede')).toBeTruthy();
    expect(ultimoMapProps.initialRegion.latitude).toBe(CENTRO_UFRPE.latitude);
    expect(ultimoMapProps.initialRegion.longitude).toBe(CENTRO_UFRPE.longitude);
  });
});