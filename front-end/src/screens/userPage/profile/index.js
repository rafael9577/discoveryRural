import { useEffect, useState } from "react";
import { View, TouchableOpacity, ScrollView, Alert } from "react-native";
import Text from "../../../../theme/components/Text";
import { SafeAreaView } from "react-native-safe-area-context";
import { useNavigation } from "@react-navigation/native";
import AsyncStorage from "@react-native-async-storage/async-storage";
import { sair } from "../../../../services/API";
import styled from "./styled";

async function buscarUsuarioLocal() {
    const json = await AsyncStorage.getItem("@app:usuario");
    return json ? JSON.parse(json) : null;
}

// Faixas de XP alinhadas com a gamificação do projeto (níveis 1 a 5)
const METAS_XP = [0, 100, 250, 500, 1000];

function calcularProgressoXP(xp) {
    const valor = Number(xp) || 0;
    const proximaMeta = METAS_XP.find((m) => valor < m);
    if (!proximaMeta) {
        return { percentual: 100, textoMeta: "Nível máximo" };
    }
    const idx = METAS_XP.indexOf(proximaMeta);
    const base = METAS_XP[idx - 1] || 0;
    const percentual = Math.min(100, Math.max(0, ((valor - base) / (proximaMeta - base)) * 100));
    return { percentual, textoMeta: `${valor} / ${proximaMeta} XP` };
}

const CONQUISTAS_PLACEHOLDER = [
    { id: "1", titulo: "1º Registro", desc: "Em breve" },
    { id: "2", titulo: "Explorador", desc: "Em breve" },
    { id: "3", titulo: "Catalogador", desc: "Em breve" },
];

export default () => {
    const navigation = useNavigation();
    const [usuario, setUsuario] = useState({
        papel: "usuario",
        nome: "Sem usuário",
        nivel: 0,
        xp: 0,
        reputacao: 0,
    });

    useEffect(() => {
        buscarUsuarioLocal().then((dados) => {
            if (!dados) return;
            setUsuario({
                nome: dados.nome || "Sem usuário",
                nivel: dados.nivel != null ? dados.nivel : 1,
                reputacao: dados.reputacao != null ? dados.reputacao : 0,
                papel: dados.papel || "usuario",
                xp: dados.xp != null ? dados.xp : 1,
            });
        });
    }, []);

    const inicial = (usuario.nome?.trim()?.[0] || "?").toUpperCase();
    const ehPesquisador = usuario.papel === "admin" || usuario.papel === "pesquisador";
    const { percentual, textoMeta } = calcularProgressoXP(usuario.xp);

    function avisarPlaceholder(titulo) {
        Alert.alert(titulo, "Esta funcionalidade ainda está em desenvolvimento e será conectada em breve.");
    }

    return (
        <SafeAreaView style={styled.safeArea}>
            <ScrollView contentContainerStyle={styled.container} showsVerticalScrollIndicator={false}>
                {/* Cabeçalho do Usuário */}
                <View style={styled.userCard}>
                    <View style={styled.userHeader}>
                        <View style={styled.avatarPlaceholder}>
                            <Text style={styled.avatarText}>{inicial}</Text>
                        </View>

                        <View style={styled.userInfo}>
                            <Text style={styled.userName} numberOfLines={1}>
                                {usuario.nome}
                            </Text>
                            <View style={styled.roleBadge}>
                                <Text style={styled.roleBadgeText}>
                                    {ehPesquisador ? "Pesquisador" : "Usuário padrão"}
                                </Text>
                            </View>
                        </View>
                    </View>

                    {/* Nível e Barra de XP */}
                    <View style={styled.xpSection}>
                        <View style={styled.xpRow}>
                            <Text style={styled.levelText}>Nível {usuario.nivel}</Text>
                            <Text style={styled.xpText}>{textoMeta}</Text>
                        </View>
                        <View style={styled.xpBarBackground}>
                            <View style={[styled.xpBarFill, { width: `${percentual}%` }]} />
                        </View>
                    </View>
                </View>

                <View style={styled.statsRow}>
                    <View style={styled.statCard}>
                        {/* o numero de avistamentos feitos pelo usuário */}
                        <Text style={styled.statValue}>{usuario.avistamentos != null ? usuario.avistamentos : '--'}</Text>
                    </View>
                    <View style={styled.statCard}>
                        <Text style={styled.statValue}>{usuario.conquistas != null ? usuario.conquistas : '--'}</Text>
                    </View>
                    <View style={styled.statCard}>
                        <Text style={styled.statValue}>{usuario.reputacao != null ? usuario.reputacao : '--'}</Text>
                    </View>
                </View>

                <View style={styled.section}>
                    <Text style={styled.sectionTitle}>Área do pesquisador</Text>

                    {/* TODO: conectar com solicitarPesquisador */}
                    <TouchableOpacity
                        style={styled.actionCard}
                        activeOpacity={0.8}
                        onPress={() => avisarPlaceholder("Solicitar acesso de pesquisador")}
                    >
                        <View style={styled.actionTextGroup}>
                            <Text style={styled.actionTitle}>Quero ser pesquisador</Text>
                            <Text style={styled.actionSubtitle}>
                                Envie sua instituição e comprovante para avaliação
                            </Text>
                        </View>
                        <View style={styled.soonBadge}>
                            <Text style={styled.soonBadgeText}>Em breve</Text>
                        </View>
                    </TouchableOpacity>

                    {/* adicionar stiled para tornar transparente se não for adm 
                    <TouchableOpacity
                    style={[styled.actionCard, styled.actionCardMuted]} 
                        activeOpacity={0.8}
                        onPress={() => avisarPlaceholder("Cadastrar novo animal")}
                    >
                        <View style={styled.actionTextGroup}>
                            <Text style={styled.actionTitle}>Cadastrar nova espécie</Text>
                            <Text style={styled.actionSubtitle}>
                                Exclusivo para pesquisadores aprovados
                            </Text>
                        </View>
                        <View style={styled.soonBadge}>
                            <Text style={styled.soonBadgeText}>Em breve</Text>
                        </View>
                    </TouchableOpacity>
                    */}
                </View>
                
                {/* Conquistas (Placeholder) */}
                <View style={styled.section}>
                    <Text style={styled.sectionTitle}>Conquistas</Text>
                    <View style={styled.achievementsRow}>
                        {CONQUISTAS_PLACEHOLDER.map((item) => (
                            <View key={item.id} style={styled.achievementCard}>
                                <View style={styled.achievementCircle} />
                                <Text style={styled.achievementTitle} numberOfLines={1}>
                                    {item.titulo}
                                </Text>
                                <Text style={styled.achievementDesc}>{item.desc}</Text>
                            </View>
                        ))}
                    </View>
                </View>

                {/* Histórico de Avistamentos (Placeholder) 
                <View style={styled.section}>
                    <Text style={styled.sectionTitle}>Meus avistamentos</Text>
                    <View style={styled.emptyBox}>
                        <Text style={styled.emptyTitle}>Histórico em construção</Text>
                        <Text style={styled.emptySubtitle}>
                            Seus registros de fauna aparecerão listados aqui.
                        </Text>
                    </View>
                </View>
                */}
                
                {/* Botão Sair */}
                <TouchableOpacity
                    style={styled.logOutButton}
                    activeOpacity={0.8}
                    onPress={() => sair(navigation)}
                >
                    <Text style={styled.logOutText}>Sair da conta</Text>
                </TouchableOpacity>
            </ScrollView>
        </SafeAreaView>
    );
};