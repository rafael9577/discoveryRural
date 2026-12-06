import React, { useState, useEffect, useRef } from "react";
import { View, TouchableOpacity, TextInput, Image, ActivityIndicator, FlatList, Modal } from "react-native";
import Text from "../../../../theme/components/Text";
import { SafeAreaView } from "react-native-safe-area-context";
import { useNavigation } from "@react-navigation/native";
import { Feather } from '@expo/vector-icons';

import styles from "./styled";
import { listarAnimais } from "../../../../services/API"; 

// quantidade de animais exibidos por página
const ANIMAIS_POR_PAGINA = 5;

export default () => {
  const [animais, setAnimais] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [buscaTexto, setBuscaTexto] = useState("");
  const [pagina, setPagina] = useState(1);
  const listaRef = useRef(null);
  
  const navigation = useNavigation();

  const carregarAnimais = async () => {
    try {
      setLoading(true);
      setError(null);
      const dados = await listarAnimais();
      setAnimais(dados);
    } catch (err) {
      console.error("Erro ao carregar os animais:", err);
      setError("Não foi possível carregar os animais.");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    carregarAnimais();
  }, []);

  const animaisFiltrados = animais.filter((item) => {
    const termo = buscaTexto.toLowerCase();
    const nome = (item.nome || item.nome_popular || "").toLowerCase();
    const descricao = (item.descricao || item.especie || "").toLowerCase();

    return nome.includes(termo) || descricao.includes(termo);
  });

  // paginação (no máximo ANIMAIS_POR_PAGINA itens por vez)
  const totalPaginas = Math.max(1, Math.ceil(animaisFiltrados.length / ANIMAIS_POR_PAGINA));
  const paginaAtual = Math.min(pagina, totalPaginas);
  const inicio = (paginaAtual - 1) * ANIMAIS_POR_PAGINA;
  const animaisDaPagina = animaisFiltrados.slice(inicio, inicio + ANIMAIS_POR_PAGINA);

  const irParaPagina = (nova) => {
    setPagina(Math.min(Math.max(nova, 1), totalPaginas));
    listaRef.current?.scrollToOffset({ offset: 0, animated: false });
  };

  const aoDigitarBusca = (texto) => {
    setBuscaTexto(texto);
    setPagina(1); // nova busca volta para a primeira página
  };

  const renderCardItem = ({ item }) => (
    <TouchableOpacity
      style={styles.cardContainer}
      onPress={() => navigation.navigate("animalDetalhe", { id: item.id, resumo: item })}
      activeOpacity={0.8}
    >
      <Image
        source={{ uri: item.imagem_url || "https://via.placeholder.com/300x180?text=Sem+Imagem" }}
        style={styles.cardImage}
        resizeMode="cover"
      />
      <View style={styles.cardTextArea}>
        <Text style={styles.cardTitle}>{item.nome || item.nome_popular || "Sem nome"}</Text>
        <Text style={styles.cardDescription} numberOfLines={3}>
          {item.breve_descricao || item.descricao || item.especie || "Sem descrição disponível."}
        </Text>
      </View>
    </TouchableOpacity>
  );

  return (
    <SafeAreaView style={styles.safeArea}>
      
      <View style={styles.header}>
        <View style={styles.headerSpacer} />
        <View style={styles.headerTitleBox}>
          <Text style={styles.headerTitleText}>ENCICLOPÉDIA</Text>
        </View>
        <View style={styles.headerSpacer} />
      </View>

      <View style={styles.buscaContainer}>
        <View style={styles.buscaInputWrapper}>
          <Feather name="search" size={20} color="#0A5133" style={styles.buscaIcon} />
          <TextInput 
            style={styles.buscaInput} 
            placeholder="Busca por nome ou espécie..." 
            placeholderTextColor="#5E6737"
            value={buscaTexto}                
            onChangeText={aoDigitarBusca}
            autoCapitalize="none"
          />
        </View>
      </View>

      {loading ? (
        <View style={styles.centerContainer}>
          <ActivityIndicator size="large" color="#A7F3D0" />
          <Text style={styles.loadingText}>Carregando animais...</Text>
        </View>
      ) : error ? (
        <View style={styles.centerContainer}>
          <Text style={styles.errorText}>{error}</Text>
          <TouchableOpacity style={styles.retryButton} onPress={carregarAnimais}>
            <Text style={styles.retryButtonText}>Tentar Novamente</Text>
          </TouchableOpacity>
        </View>
      ) : (
        <View style={{ flex: 1, width: "100%", marginTop: 10 }}>
          <FlatList
            ref={listaRef}
            data={animaisDaPagina}
            keyExtractor={(item, index) => item.id ? item.id.toString() : index.toString()}
            renderItem={renderCardItem}
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{ paddingBottom: 20 }}
            ListFooterComponent={
              animaisFiltrados.length > ANIMAIS_POR_PAGINA ? (
                <View style={styles.paginacaoContainer}>
                  <TouchableOpacity
                    style={[styles.paginacaoBotao, paginaAtual === 1 && styles.paginacaoBotaoDesativado]}
                    onPress={() => irParaPagina(paginaAtual - 1)}
                    disabled={paginaAtual === 1}
                    accessibilityRole="button"
                    accessibilityLabel="Página anterior"
                  >
                    <Feather name="chevron-left" size={22} color="#FFFFFF" />
                  </TouchableOpacity>

                  <Text style={styles.paginacaoTexto}>
                    Página {paginaAtual} de {totalPaginas}
                  </Text>

                  <TouchableOpacity
                    style={[styles.paginacaoBotao, paginaAtual === totalPaginas && styles.paginacaoBotaoDesativado]}
                    onPress={() => irParaPagina(paginaAtual + 1)}
                    disabled={paginaAtual === totalPaginas}
                    accessibilityRole="button"
                    accessibilityLabel="Próxima página"
                  >
                    <Feather name="chevron-right" size={22} color="#FFFFFF" />
                  </TouchableOpacity>
                </View>
              ) : null
            }
            ListEmptyComponent={
              <View style={styles.centerContainer}>
                <Text style={styles.emptyText}>Nenhum animal encontrado.</Text>
              </View>
            }
          />
        </View>
      )}
      
      <Modal 
        transparent={true}
        animationType='none'
        visible={loading}
      />
    </SafeAreaView>
  );
};