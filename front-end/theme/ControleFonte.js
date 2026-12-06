import React from 'react';
import { View, Text, TouchableOpacity, StyleSheet } from 'react-native';
import { useAcessibilidade } from '../context/AcessibilidadeContext';

export default function ControleFonte({ style }) {
  const {
    escala,
    podeAumentar,
    podeDiminuir,
    aumentarFonte,
    diminuirFonte,
    resetarFonte,
  } = useAcessibilidade();

  const percentual = `${Math.round(escala * 100)}%`;

  return (
    <View style={[styles.container, style]} accessibilityRole="toolbar" accessibilityLabel="Controle de tamanho da fonte">
      <TouchableOpacity
        style={[styles.botao, !podeDiminuir && styles.botaoDesativado]}
        onPress={diminuirFonte}
        disabled={!podeDiminuir}
        accessibilityRole="button"
        accessibilityLabel="Diminuir fonte"
      >
        <Text style={styles.textoBotao}>A-</Text>
      </TouchableOpacity>

      <TouchableOpacity
        style={styles.botaoCentro}
        onPress={resetarFonte}
        accessibilityRole="button"
        accessibilityLabel="Restaurar tamanho padrão da fonte"
      >
        <Text style={styles.textoPercentual}>{percentual}</Text>
      </TouchableOpacity>

      <TouchableOpacity
        style={[styles.botao, !podeAumentar && styles.botaoDesativado]}
        onPress={aumentarFonte}
        disabled={!podeAumentar}
        accessibilityRole="button"
        accessibilityLabel="Aumentar fonte"
      >
        <Text style={styles.textoBotao}>A+</Text>
      </TouchableOpacity>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    position: 'absolute',
    bottom: 85,
    right: 16,
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: '#0A5133',
    borderRadius: 24,
    paddingHorizontal: 6,
    paddingVertical: 4,
    elevation: 6,
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 2 },
    shadowOpacity: 0.25,
    shadowRadius: 4,
    zIndex: 999,
  },
  botao: {
    paddingHorizontal: 10,
    paddingVertical: 6,
    borderRadius: 16,
  },
  botaoDesativado: {
    opacity: 0.4,
  },
  botaoCentro: {
    paddingHorizontal: 8,
    paddingVertical: 6,
    borderLeftWidth: 1,
    borderRightWidth: 1,
    borderColor: 'rgba(255, 255, 255, 0.25)',
  },
  textoBotao: {
    color: '#FFFFFF',
    fontSize: 14,
    fontWeight: 'bold',
  },
  textoPercentual: {
    color: '#A7F3D0',
    fontSize: 12,
    fontWeight: '600',
  },
});