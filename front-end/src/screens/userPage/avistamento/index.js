import React, { useState, useEffect, useRef } from "react";
import { View, TouchableOpacity, TextInput, Modal, ActivityIndicator, Alert, ScrollView } from "react-native";
import Text from "../../../../theme/components/Text";
import { SafeAreaView } from "react-native-safe-area-context";
import { useNavigation } from "@react-navigation/native";
// polygon desenha o contorno do campus e provider_google garante os recursos do google maps
import MapView, { Polygon, PROVIDER_GOOGLE } from "react-native-maps";
import * as Location from "expo-location";
import { Ionicons } from "@expo/vector-icons";

import style from "./styled";
import { listarAnimais, registrarAvistamento } from "../../../../services/API";
// importa as coordenadas da ufrpe sede e as funcoes que travam a camera e validam o ponto
import {
  CENTRO_UFRPE,
  POLIGONO_UFRPE_SEDE,
  LIMITES_CAMERA_UFRPE,
  pontoDentroDaUFRPE,
  restringirCentroCamera,
} from "../../../utils/ufrpeLimites";

const mensagemErro = (err) => {
  const msg = err?.message || "";
  if (msg.includes("Network request failed")) {
    return "Sem conexão com o servidor. Verifique a internet e tente de novo.";
  }
  return msg || "Não foi possível registrar o avistamento.";
};

export default () => {
  const navigation = useNavigation();
  // referencia para controlar a camera do mapa (travar bordas e puxar de volta)
  const mapRef = useRef(null);

  const [animais, setAnimais] = useState([]);
  const [erroAnimais, setErroAnimais] = useState(false);
  const [animalId, setAnimalId] = useState(null);
  const [descricao, setDescricao] = useState("");
  
  const [coordenadas, setCoordenadas] = useState(null);
  const [mapaVisivel, setMapaVisivel] = useState(false);
  // inicia a regiao do mapa ja centralizada na ufrpe sede
  const [regiaoMapa, setRegiaoMapa] = useState(CENTRO_UFRPE);
  // guarda se o pino central esta dentro (true) ou fora (false) do poligono do campus
  const [dentroDaArea, setDentroDaArea] = useState(true);

  const [loading, setLoading] = useState(false);
  const [obtendoLocalizacao, setObtendoLocalizacao] = useState(false);

  const carregarAnimais = async () => {
    try {
      setErroAnimais(false);
      setAnimais(await listarAnimais());
    } catch (err) {
      console.error("Erro ao carregar animais:", err);
      setErroAnimais(true);
    }
  };

  useEffect(() => {
    carregarAnimais();
    solicitarPermissaoLocalizacao();
  }, []);

  const solicitarPermissaoLocalizacao = async () => {
    setObtendoLocalizacao(true);
    try {
      let { status } = await Location.requestForegroundPermissionsAsync();
      // se negar permissao, abre no centro da ufrpe
      if (status !== 'granted') {
        setRegiaoMapa(CENTRO_UFRPE);
        setDentroDaArea(true);
        return;
      }

      let location = await Location.getCurrentPositionAsync({});
      const { latitude, longitude } = location.coords;

      // so usa o gps atual se o usuario estiver dentro da ufrpe; senao, abre no centro do campus
      if (pontoDentroDaUFRPE(latitude, longitude)) {
        setRegiaoMapa({
          latitude,
          longitude,
          latitudeDelta: 0.005,
          longitudeDelta: 0.005,
        });
      } else {
        setRegiaoMapa(CENTRO_UFRPE);
      }
      setDentroDaArea(true);
    } catch (err) {
      setRegiaoMapa(CENTRO_UFRPE);
      setDentroDaArea(true);
    } finally {
      setObtendoLocalizacao(false);
    }
  };

  const abrirMapa = () => {
    // se ja marcou um ponto antes, reabre nele; senao, usa a posicao inicial
    const base = coordenadas
      ? { ...coordenadas, latitudeDelta: 0.005, longitudeDelta: 0.005 }
      : regiaoMapa || CENTRO_UFRPE;
    setRegiaoMapa(base);
    // verifica se o ponto inicial esta dentro da ufrpe antes de abrir o modal
    setDentroDaArea(pontoDentroDaUFRPE(base.latitude, base.longitude));
    setMapaVisivel(true);
  };

  // atualiza a coordenada e verifica em tempo real se o pino esta dentro do poligono enquanto arrasta
  const aoMoverMapa = (region) => {
    setRegiaoMapa(region);
    setDentroDaArea(pontoDentroDaUFRPE(region.latitude, region.longitude));
  };

  // quando solta o dedo do mapa, checa se a camera escapou do retangulo limite e puxa de volta
  const aoFinalizarMovimentoMapa = (region) => {
    const foraLat =
      region.latitude < LIMITES_CAMERA_UFRPE.southWest.latitude ||
      region.latitude > LIMITES_CAMERA_UFRPE.northEast.latitude;
    const foraLng =
      region.longitude < LIMITES_CAMERA_UFRPE.southWest.longitude ||
      region.longitude > LIMITES_CAMERA_UFRPE.northEast.longitude;

    if (foraLat || foraLng) {
      const corrigida = restringirCentroCamera(region, LIMITES_CAMERA_UFRPE);
      mapRef.current?.animateToRegion(corrigida, 250);
      aoMoverMapa(corrigida);
      return;
    }

    aoMoverMapa(region);
  };

  const confirmarLocalizacao = () => {
    // bloqueia a confirmacao se o pino estiver fora do contorno da ufrpe
    if (!pontoDentroDaUFRPE(regiaoMapa.latitude, regiaoMapa.longitude)) {
      Alert.alert(
        "Fora da UFRPE Sede",
        "Mova o marcador para dentro da área delimitada do campus antes de confirmar."
      );
      return;
    }

    setCoordenadas({
      latitude: regiaoMapa.latitude,
      longitude: regiaoMapa.longitude,
    });
    setMapaVisivel(false);
  };

  const salvarOcorrencia = async () => {
    if (!animalId || !coordenadas) {
      Alert.alert("Atenção", "Escolha o animal e marque o local.");
      return;
    }

    // dupla verificacao antes de enviar para a api
    if (!pontoDentroDaUFRPE(coordenadas.latitude, coordenadas.longitude)) {
      Alert.alert("Local inválido", "As coordenadas precisam estar dentro da UFRPE Sede.");
      return;
    }

    try {
      setLoading(true);
      
      await registrarAvistamento({
        animal_id: animalId,
        latitude: coordenadas.latitude,
        longitude: coordenadas.longitude,
        local_nome: descricao.trim(),
      });
      Alert.alert("Sucesso", "Avistamento registrado! Ele já aparece no mapa.");
      navigation.goBack(); 
    } catch (err) {
      console.error("Erro ao salvar:", err);
      Alert.alert("Não foi possível registrar", mensagemErro(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <SafeAreaView style={style.SafeAreaView}>
      
      {/* CABEÇALHO */}
      <View style={style.header}>
        <View style={style.headerSpacer} />
        
        <View style={style.headerTitleBox}>
          <Text style={style.headerTitleText}>NOVA OCORRÊNCIA</Text>
        </View>

        <TouchableOpacity onPress={() => navigation.goBack()} style={style.backButton}>
          <Ionicons name="arrow-back" size={24} color="#FFFFFF" />
        </TouchableOpacity>
      </View>

      <View style={style.formContainer}>
        <Text style={style.chipsLabel}>Animal avistado</Text>
        {erroAnimais ? (
          <TouchableOpacity onPress={carregarAnimais}>
            <Text style={style.chipsErro}>Não foi possível carregar os animais. Toque para tentar de novo.</Text>
          </TouchableOpacity>
        ) : (
          <ScrollView horizontal showsHorizontalScrollIndicator={false} style={style.chipsRow}>
            {animais.map((a) => (
              <TouchableOpacity
                key={a.id}
                style={[style.chip, animalId === a.id && style.chipAtivo]}
                onPress={() => setAnimalId(a.id)}
              >
                <Text style={style.chipText}>{a.nome_popular}</Text>
              </TouchableOpacity>
            ))}
          </ScrollView>
        )}

        <TextInput
          style={[style.input, style.textArea]}
          placeholder="Local ou descrição (até 120 caracteres)..."
          placeholderTextColor="#E0E0E0"
          value={descricao}
          onChangeText={setDescricao}
          maxLength={120}
          multiline
          numberOfLines={4}
        />

        <View style={style.locationCard}>
          <Text style={style.locationTitle}>Localização da Ocorrência</Text>
          {coordenadas ? (
            <Text style={style.locationCoords}>
              Lat: {coordenadas.latitude.toFixed(5)} {"\n"}Lon: {coordenadas.longitude.toFixed(5)}
            </Text>
          ) : (
            <Text style={style.locationCoords}>Nenhum local marcado</Text>
          )}
          
          <TouchableOpacity 
            style={style.mapButton} 
            onPress={abrirMapa}
            disabled={obtendoLocalizacao}
          >
            <Text style={style.mapButtonText}>
              {obtendoLocalizacao ? "Obtendo GPS..." : (coordenadas ? "Ajustar no Mapa" : "Marcar Localização")}
            </Text>
          </TouchableOpacity>
        </View>
      </View>

      <TouchableOpacity style={style.submitButton} onPress={salvarOcorrencia} disabled={loading}>
        <Text style={style.submitButtonText}>Gravar Ocorrência</Text>
      </TouchableOpacity>

      {loading && (
        <View style={style.centerContainer}>
          <ActivityIndicator size="large" color="#FFFFFF" />
          <Text style={style.loadingText}>Salvando registro...</Text>
        </View>
      )}

      <Modal visible={mapaVisivel} animationType="slide" transparent={false}>
        <View style={style.mapContainer}>
          <MapView
            ref={mapRef}
            provider={PROVIDER_GOOGLE}
            style={style.map}
            initialRegion={regiaoMapa}
            // trava o zoom minimo e maximo para nao mostrar o mapa-mundi
            minZoomLevel={15}
            maxZoomLevel={20}
            // assim que o mapa carrega, aplica a caixa invisivel que trava o arrasto
            onMapReady={() =>
              mapRef.current?.setMapBoundaries(
                LIMITES_CAMERA_UFRPE.northEast,
                LIMITES_CAMERA_UFRPE.southWest
              )
            }
            onRegionChange={aoMoverMapa}
            onRegionChangeComplete={aoFinalizarMovimentoMapa}
            showsUserLocation={true}
          >
            {/* desenha o contorno da ufrpe e muda de verde para vermelho se o pino sair */}
            <Polygon
              coordinates={POLIGONO_UFRPE_SEDE}
              strokeColor={dentroDaArea ? "#2E7D32" : "#FF3B30"}
              fillColor={dentroDaArea ? "rgba(46, 125, 50, 0.14)" : "rgba(255, 59, 48, 0.14)"}
              strokeWidth={2.5}
            />
          </MapView>

          {/* selo no topo avisando se o pino esta dentro ou fora da area permitida */}
          <View style={[style.mapStatusBadge, dentroDaArea ? style.mapStatusValid : style.mapStatusInvalid]}>
            <Text style={style.mapStatusText}>
              {dentroDaArea ? "Dentro da UFRPE Sede" : "Fora dos limites da UFRPE Sede"}
            </Text>
          </View>
          
          {/* pino fixo no centro; fica cinza quando sai da ufrpe */}
          <View style={style.fixedMarker}>
            <View style={[style.markerDot, !dentroDaArea && style.markerOut]} />
            <View style={[style.markerStick, !dentroDaArea && style.markerOut]} />
          </View>

          <View style={style.mapFooter}>
            <TouchableOpacity style={style.cancelMapButton} onPress={() => setMapaVisivel(false)}>
              <Text style={style.cancelMapButtonText}>Cancelar</Text>
            </TouchableOpacity>
            
            {/* botao de confirmar fica apagado visualmente quando esta fora da area */}
            <TouchableOpacity
              style={[style.confirmMapButton, !dentroDaArea && style.confirmMapButtonDisabled]}
              onPress={confirmarLocalizacao}
            >
              <Text style={style.confirmMapButtonText}>Confirmar Local</Text>
            </TouchableOpacity>
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
};