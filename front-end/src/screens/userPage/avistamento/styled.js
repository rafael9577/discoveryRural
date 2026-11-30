import { StyleSheet, Dimensions } from "react-native";

const { width, height } = Dimensions.get("window");

export default StyleSheet.create({
    SafeAreaView: {
        backgroundColor: "#0A5133",
        flex: 1,
    },
    
    header: {
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        paddingHorizontal: 16,
        paddingVertical: 12,
        backgroundColor: 'transparent',
        zIndex: 2, 
    },
    headerSpacer: {
        width: 40, 
    },
    headerTitleBox: {
        flex: 1,
        alignItems: 'center',
    },
    headerTitleText: {
        fontSize: 22,
        fontWeight: 'bold',
        color: '#FFFFFF', 
    },
    backButton: {
        width: 40,
        height: 40,
        alignItems: 'center',
        justifyContent: 'center',
        borderWidth: 1,
        borderColor: '#1B5E20',
        borderRadius: 12,
        backgroundColor: '#2E7D32',
    },

    /* FORMULÁRIO E CARDS */
    formContainer: {
        flex: 1,
        width: "95%",
        alignSelf: "center",
        marginTop: 10,
    },
    input: {
        backgroundColor: "#2E7D32",
        borderRadius: 20,
        borderWidth: 2,
        borderColor: "#1B5E20",
        paddingHorizontal: 15,
        height: 55,
        marginBottom: 15,
        color: "#FFFFFF",
        fontSize: 16,
    },
    textArea: {
        height: 120,
        textAlignVertical: "top",
        paddingTop: 15,
    },
    locationCard: {
        backgroundColor: "#2E7D32",
        padding: 20,
        borderRadius: 20,
        borderWidth: 2,
        borderColor: "#1B5E20",
        marginTop: 5,
        alignItems: "center",
    },
    locationTitle: {
        color: "#FFFFFF",
        fontWeight: "bold",
        fontSize: 16,
        marginBottom: 10,
    },
    locationCoords: {
        color: "#E0E0E0",
        fontSize: 14,
        marginBottom: 15,
        textAlign: "center",
    },
    
    /* BOTÕES */
    mapButton: {
        backgroundColor: "#268596",
        paddingVertical: 12,
        paddingHorizontal: 25,
        borderRadius: 20,
        width: "100%",
    },
    mapButtonText: {
        color: "#FFFFFF",
        fontWeight: "bold",
        textAlign: "center",
        fontSize: 16,
    },
    submitButton: {
        backgroundColor: "#268596",
        width: "95%",
        alignSelf: 'center',
        paddingVertical: 15,
        borderRadius: 20,
        marginBottom: 20,
    },
    submitButtonText: {
        color: "#FFFFFF",
        fontWeight: "bold",
        textAlign: "center",
        fontSize: 18,
    },
    
    centerContainer: {
        position: 'absolute',
        top: 0, left: 0, right: 0, bottom: 0,
        justifyContent: 'center',
        alignItems: 'center',
        backgroundColor: 'rgba(0,0,0, 0.7)',
        zIndex: 10,
    },
    loadingText: {
        color: "#FFFFFF",
        marginTop: 10,
        fontWeight: "bold",
    },
    mapContainer: {
        flex: 1,
    },
    map: {
        width: width,
        height: height,
    },
    fixedMarker: {
        position: 'absolute',
        top: '50%',
        left: '50%',
        marginLeft: -10,
        marginTop: -30,
        alignItems: 'center',
    },
    markerDot: {
        width: 20,
        height: 20,
        backgroundColor: '#FF3B30',
        borderRadius: 10,
        borderWidth: 2,
        borderColor: '#FFFFFF',
    },
    markerStick: {
        width: 3,
        height: 20,
        backgroundColor: '#FF3B30',
    },
    mapFooter: {
        position: 'absolute',
        bottom: 40,
        left: 20,
        right: 20,
        flexDirection: 'row',
        justifyContent: 'space-between',
    },
    cancelMapButton: {
        backgroundColor: 'rgba(0,0,0,0.6)',
        paddingVertical: 15,
        borderRadius: 20,
        flex: 0.45,
    },
    cancelMapButtonText: {
        color: "#FFFFFF",
        fontWeight: "bold",
        textAlign: "center",
    },
    confirmMapButton: {
        backgroundColor: "#268596",
        paddingVertical: 15,
        borderRadius: 20,
        flex: 0.5,
    },
    confirmMapButtonText: {
        color: "#FFFFFF",
        fontWeight: "bold",
        textAlign: "center",
        fontSize: 16,
    },

    /* ESCOLHA DO ANIMAL */
    chipsLabel: {
        color: "#FFFFFF",
        fontWeight: "bold",
        marginLeft: 5,
        marginBottom: 8,
    },
    chipsRow: {
        flexGrow: 0,
        marginBottom: 15,
    },
    chip: {
        backgroundColor: "#2E7D32",
        borderRadius: 20,
        borderWidth: 2,
        borderColor: "#1B5E20",
        paddingVertical: 10,
        paddingHorizontal: 16,
        marginRight: 8,
    },
    chipAtivo: {
        backgroundColor: "#268596",
        borderColor: "#FFFFFF",
    },
    chipText: {
        color: "#FFFFFF",
        fontSize: 15,
    },
    chipsErro: {
        color: "#FFFFFF",
        marginLeft: 5,
        marginBottom: 15,
    },

    mapStatusBadge: {
        position: 'absolute',
        top: 50,
        alignSelf: 'center',
        paddingVertical: 10,
        paddingHorizontal: 18,
        borderRadius: 20,
        borderWidth: 1.5,
        borderColor: '#FFFFFF',
    },
    mapStatusValid: {
        backgroundColor: '#2E7D32',
    },
    mapStatusInvalid: {
        backgroundColor: '#C62828',
    },
    mapStatusText: {
        color: '#FFFFFF',
        fontWeight: 'bold',
        fontSize: 14,
    },
    markerOut: {
        backgroundColor: '#8E8E93',
    },
    confirmMapButtonDisabled: {
        backgroundColor: '#607D8B',
        opacity: 0.75,
    },    
});
