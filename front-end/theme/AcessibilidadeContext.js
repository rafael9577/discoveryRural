import React, { createContext, useContext, useEffect, useState } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';

const CHAVE_STORAGE = '@app:escala_fonte';
export const ESCALA_PADRAO = 1;
export const ESCALA_MIN = 0.85;
export const ESCALA_MAX = 1.45;
const PASSO = 0.1;

const AcessibilidadeContext = createContext({
  escala: ESCALA_PADRAO,
  podeAumentar: true,
  podeDiminuir: true,
  aumentarFonte: () => {},
  diminuirFonte: () => {},
  resetarFonte: () => {},
  escalar: (tamanho) => tamanho,
});

const normalizarEscala = (valor) => {
  const limitado = Math.min(ESCALA_MAX, Math.max(ESCALA_MIN, valor));
  return Math.round(limitado * 100) / 100;
};

export function AcessibilidadeProvider({ children }) {
  const [escala, setEscala] = useState(ESCALA_PADRAO);

  useEffect(() => {
    AsyncStorage.getItem(CHAVE_STORAGE)
      .then((salvo) => {
        if (!salvo) return;
        const numero = Number(salvo);
        if (!Number.isNaN(numero)) {
          setEscala(normalizarEscala(numero));
        }
      })
      .catch(() => {});
  }, []);

  const atualizarEscala = (novoValor) => {
    const ajustada = normalizarEscala(novoValor);
    setEscala(ajustada);
    AsyncStorage.setItem(CHAVE_STORAGE, String(ajustada)).catch(() => {});
  };

  const aumentarFonte = () => atualizarEscala(escala + PASSO);
  const diminuirFonte = () => atualizarEscala(escala - PASSO);
  const resetarFonte = () => atualizarEscala(ESCALA_PADRAO);
  const escalar = (tamanhoBase) => Math.round((Number(tamanhoBase) || 14) * escala);

  return (
    <AcessibilidadeContext.Provider
      value={{
        escala,
        podeAumentar: escala < ESCALA_MAX,
        podeDiminuir: escala > ESCALA_MIN,
        aumentarFonte,
        diminuirFonte,
        resetarFonte,
        escalar,
      }}
    >
      {children}
    </AcessibilidadeContext.Provider>
  );
}

export function useAcessibilidade() {
  return useContext(AcessibilidadeContext);
}