import React from 'react';
import { Text as RNText, StyleSheet } from 'react-native';
import { useAcessibilidade } from '../context/AcessibilidadeContext';

export default function Texto({ style, ...props }) {
  const { escala } = useAcessibilidade();
  const estiloResolvido = StyleSheet.flatten(style) || {};
  const tamanhoBase = estiloResolvido.fontSize || 14;

  return (
    <RNText
      {...props}
      style={[style, { fontSize: Math.round(tamanhoBase * escala) }]}
    />
  );
}