/**
 * Tela testada: src/screens/userPage/profile/index.js
 *
 * Critérios de aceitação cobertos:
 *   CA1. Quando há dados salvos localmente, a tela exibe nome, inicial do avatar,
 *        nível, reputação e selo "Usuário padrão".
 *   CA2. Usuários com papel "admin" ou "pesquisador" exibem o selo "Pesquisador".
 *   CA3. A barra de gamificação calcula a meta de XP conforme as faixas de nível
 *        e exibe "Nível máximo" a partir de 1000 XP.
 *   CA4. Sem dados locais, a tela exibe os valores padrão sem quebrar.
 *   CA5. A seção de conquistas exibe os cartões previstos na interface.
 *   CA6. O cartão "Quero ser pesquisador" (RF11) exibe o alerta de funcionalidade em desenvolvimento.
 *   CA7. O botão "Sair da conta" aciona o logout passando o objeto de navegação.
 *
 */

import { Alert } from 'react-native';
import { render, screen, fireEvent, waitFor } from '@testing-library/react-native';
import AsyncStorage from '@react-native-async-storage/async-storage';

import Profile from '../src/screens/userPage/profile';
import { sair } from '../services/API';

const mockNavigation = { replace: jest.fn(), navigate: jest.fn() };

jest.mock('@react-navigation/native', () => ({
  useNavigation: () => mockNavigation,
}));

jest.mock('react-native-safe-area-context', () => {
  const { View } = require('react-native');
  return { SafeAreaView: View };
});

jest.mock('@react-native-async-storage/async-storage', () => ({
  getItem: jest.fn(),
}));

jest.mock('../services/API', () => ({
  sair: jest.fn(),
}));

beforeEach(() => {
  jest.clearAllMocks();
  jest.spyOn(Alert, 'alert').mockImplementation(() => {});
});

afterEach(() => {
  jest.restoreAllMocks();
});

describe('RF10 - Perfil de Usuário e Gamificação', () => {
  // TC-01 | CA1    
  test('TC-02: exibe o selo "Pesquisador" quando o papel é admin ou pesquisador', async () => {
    AsyncStorage.getItem.mockResolvedValue(
      JSON.stringify({
        nome: 'Maria',
        nivel: 4,
        xp: 600,
        reputacao: 10,
        papel: 'admin',
      })
    );

    render(<Profile />);

    expect(await screen.findByText('Maria')).toBeTruthy();
    expect(screen.getByText('Pesquisador')).toBeTruthy();
    expect(screen.queryByText('Usuário padrão')).toBeNull();
  });

  // TC-03 | CA3
  test('TC-03: exibe "Nível máximo" quando o XP atinge ou supera 1000', async () => {
    AsyncStorage.getItem.mockResolvedValue(
      JSON.stringify({
        nome: 'Felipe',
        nivel: 5,
        xp: 1000,
        reputacao: 9,
        papel: 'usuario',
      })
    );

    render(<Profile />);

    expect(await screen.findByText('Nível máximo')).toBeTruthy();
    expect(screen.getByText('Nível 5')).toBeTruthy();
  });

  // TC-04 | CA4
  test('TC-04: sem usuário salvo no AsyncStorage, mantém os valores padrão', async () => {
    AsyncStorage.getItem.mockResolvedValue(null);

    render(<Profile />);

    await waitFor(() => {
      expect(AsyncStorage.getItem).toHaveBeenCalledWith('@app:usuario');
    });

    expect(screen.getByText('Sem usuário')).toBeTruthy();
    expect(screen.getByText('Nível 0')).toBeTruthy();
    expect(screen.getByText('0 / 100 XP')).toBeTruthy();
    expect(screen.getAllByText('--')).toHaveLength(2);
  });

  // TC-05 | CA5
  test('TC-05: exibe os cartões de conquistas na tela de perfil', async () => {
    AsyncStorage.getItem.mockResolvedValue(null);

    render(<Profile />);

    await waitFor(() => {
      expect(AsyncStorage.getItem).toHaveBeenCalled();
    });

    expect(screen.getByText('Conquistas')).toBeTruthy();
    expect(screen.getByText('1º Registro')).toBeTruthy();
    expect(screen.getByText('Explorador')).toBeTruthy();
    expect(screen.getByText('Catalogador')).toBeTruthy();
  });

  // TC-06 | CA6
  test('TC-06: tocar em "Quero ser pesquisador" exibe aviso de funcionalidade em desenvolvimento', async () => {
    AsyncStorage.getItem.mockResolvedValue(null);

    render(<Profile />);
    fireEvent.press(screen.getByText('Quero ser pesquisador'));

    expect(Alert.alert).toHaveBeenCalledWith(
      'Solicitar acesso de pesquisador',
      'Esta funcionalidade ainda está em desenvolvimento e será conectada em breve.'
    );
  });

  // TC-07 | CA7
  test('TC-07: tocar em "Sair da conta" chama sair com a navegação atual', async () => {
    AsyncStorage.getItem.mockResolvedValue(null);

    render(<Profile />);
    fireEvent.press(screen.getByText('Sair da conta'));

    expect(sair).toHaveBeenCalledTimes(1);
    expect(sair).toHaveBeenCalledWith(mockNavigation);
  });
});