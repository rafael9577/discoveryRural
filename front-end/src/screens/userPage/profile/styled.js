import { StyleSheet } from "react-native";

export default StyleSheet.create({
    safeArea: {
        flex: 1,
        backgroundColor: "#0A5133",
    },
    container: {
        paddingHorizontal: 20,
        paddingTop: 20,
        paddingBottom: 36,
    },

    /* Cabeçalho do Usuário */
    userCard: {
        backgroundColor: "#0F6641",
        borderRadius: 16,
        padding: 18,
        borderWidth: 1,
        borderColor: "rgba(255, 255, 255, 0.12)",
    },
    userHeader: {
        flexDirection: "row",
        alignItems: "center",
    },
    avatarPlaceholder: {
        width: 72,
        height: 72,
        borderRadius: 36,
        backgroundColor: "#268596",
        alignItems: "center",
        justifyContent: "center",
        borderWidth: 2,
        borderColor: "rgba(255, 255, 255, 0.25)",
    },
    avatarText: {
        fontSize: 28,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
    userInfo: {
        flex: 1,
        marginLeft: 16,
    },
    userName: {
        fontSize: 22,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
    roleBadge: {
        alignSelf: "flex-start",
        marginTop: 6,
        paddingHorizontal: 10,
        paddingVertical: 4,
        borderRadius: 999,
        backgroundColor: "rgba(255, 255, 255, 0.14)",
    },
    roleBadgeText: {
        fontSize: 12,
        fontWeight: "600",
        color: "#D8F3E5",
    },

    /* Barra de XP */
    xpSection: {
        marginTop: 18,
    },
    xpRow: {
        flexDirection: "row",
        justifyContent: "space-between",
        alignItems: "center",
        marginBottom: 8,
    },
    levelText: {
        fontSize: 15,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
    xpText: {
        fontSize: 13,
        color: "#BFE3D0",
    },
    xpBarBackground: {
        height: 8,
        borderRadius: 4,
        backgroundColor: "rgba(0, 0, 0, 0.28)",
        overflow: "hidden",
    },
    xpBarFill: {
        height: "100%",
        borderRadius: 4,
        backgroundColor: "#4ADE80",
    },

    /* Estatísticas */
    statsRow: {
        flexDirection: "row",
        gap: 10,
        marginTop: 14,
    },
    statCard: {
        flex: 1,
        backgroundColor: "#0F6641",
        borderRadius: 14,
        paddingVertical: 14,
        alignItems: "center",
        borderWidth: 1,
        borderColor: "rgba(255, 255, 255, 0.1)",
    },
    statValue: {
        fontSize: 18,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
    statLabel: {
        fontSize: 12,
        color: "#BFE3D0",
        marginTop: 4,
    },

    /* Seções */
    section: {
        marginTop: 22,
    },
    sectionTitle: {
        fontSize: 16,
        fontWeight: "bold",
        color: "#FFFFFF",
        marginBottom: 10,
    },

    /* Cartões de Ação (Placeholders) */
    actionCard: {
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        backgroundColor: "#14754B",
        borderRadius: 14,
        padding: 14,
        marginBottom: 10,
        borderWidth: 1,
        borderColor: "rgba(255, 255, 255, 0.14)",
    },
    actionCardMuted: {
        backgroundColor: "rgba(15, 102, 65, 0.65)",
        borderStyle: "dashed",
    },
    actionTextGroup: {
        flex: 1,
        paddingRight: 10,
    },
    actionTitle: {
        fontSize: 15,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
    actionSubtitle: {
        fontSize: 12,
        color: "#C4E4D3",
        marginTop: 3,
    },
    soonBadge: {
        paddingHorizontal: 10,
        paddingVertical: 5,
        borderRadius: 999,
        backgroundColor: "#268596",
    },
    soonBadgeText: {
        fontSize: 11,
        fontWeight: "bold",
        color: "#FFFFFF",
    },

    /* Conquistas (Placeholder) */
    achievementsRow: {
        flexDirection: "row",
        gap: 10,
    },
    achievementCard: {
        flex: 1,
        backgroundColor: "#0F6641",
        borderRadius: 14,
        paddingVertical: 14,
        paddingHorizontal: 8,
        alignItems: "center",
        borderWidth: 1,
        borderColor: "rgba(255, 255, 255, 0.1)",
    },
    achievementCircle: {
        width: 40,
        height: 40,
        borderRadius: 20,
        backgroundColor: "rgba(255, 255, 255, 0.14)",
        borderWidth: 1,
        borderStyle: "dashed",
        borderColor: "rgba(255, 255, 255, 0.35)",
        marginBottom: 8,
    },
    achievementTitle: {
        fontSize: 12,
        fontWeight: "bold",
        color: "#FFFFFF",
        textAlign: "center",
    },
    achievementDesc: {
        fontSize: 11,
        color: "#A9D3BD",
        marginTop: 2,
    },

    /* Histórico Vazio (Placeholder) */
    emptyBox: {
        backgroundColor: "rgba(15, 102, 65, 0.65)",
        borderRadius: 14,
        padding: 20,
        alignItems: "center",
        borderWidth: 1,
        borderStyle: "dashed",
        borderColor: "rgba(255, 255, 255, 0.2)",
    },
    emptyTitle: {
        fontSize: 14,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
    emptySubtitle: {
        fontSize: 12,
        color: "#BFE3D0",
        textAlign: "center",
        marginTop: 4,
    },

    /* Botão Sair */
    logOutButton: {
        width: "100%",
        paddingVertical: 14,
        backgroundColor: "#268596",
        borderRadius: 14,
        alignItems: "center",
        marginTop: 28,
    },
    logOutText: {
        fontSize: 16,
        fontWeight: "bold",
        color: "#FFFFFF",
    },
});