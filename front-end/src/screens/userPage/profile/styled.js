import { StyleSheet } from "react-native";

export default StyleSheet.create({
    safeArea: {
        backgroundColor: "#0A5133",
        flex: 1,
    },
    userView:{
        flex:"40%",
        alignItems: "flex-start",
        flexDirection: "row",
        marginTop: 100,
        marginHorizontal: 20,
        borderRadius: 15,
        alignItems: 'center', 
    },
    userDescription:{
        marginLeft: 25,
    },
    iconUser:{
        width: 100, 
        height: 100, 
        borderRadius: 50, 
        margin: 10,

    },
    logOutButton: {
        width: 200, 
        padding: 10 ,
        backgroundColor: '#268596',
        borderRadius: 15,
        alignItems: 'center',
        alignSelf: 'center',
        marginTop: 20,
    }
});