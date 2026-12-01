import { useEffect, useState } from "react";
import { View, Text, TouchableOpacity, Image } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useNavigation } from "@react-navigation/native";
import AsyncStorage from "@react-native-async-storage/async-storage";
import { sair } from "../../../../services/API";
import styled from "./styled";

const userImage = "https://lh3.googleusercontent.com/rd-d/ALs6j_FN-LhDq-U3XLW2DKZfXWvMYXMxm_4Uwbg4BITSliZU_Zsxk5-0orxSOwqkgTP5htj4Yd86A1nzFCGaoxRu3f6u3Ea2Xp-JtmO1hbgNDqWgnbJX0Gvcsd_K21KBC-4nCvGyvojwIQBTJnDmwb9t6DNdF4yqXf7jHpSNkFXxUr3JwFKcmQAgCaf92MGuZaefvxl2bkueS-dRoqSkBMt1BRnsGwo13aUVPx6DPSCqibEhWhlg_VnzacIE-UdjZ__MEmiYDLW1KoWvbDHCN2LK45cwMqQi0jKp8ZNV3OQ6g5hy-z5UW7btIMf-K7J2Tp3D5endtyeBUr_13awatiF2XJ2VjBvvR6deEltivHMHTUltkbTi7eVHpl_JtrO60DiS2EuplH3KnA-V9EAQORhKw20x4nB_8mRabo4sbUq3gYeHHObpEn93f8WLWZDVOFbjbKyWaYnLWn40WxcnnB8kEovbuVq1aOhsKeZllfwCprSr9SVdhJZ4pc8hzyv-i4sxuUw7yo5LRV-4nDPQOhw0is5p9seJiKN41wrs6F2DKpdCMd6W9Zg_3rQJamjoodht8TxvAc_nAWSyCx7iPMbFaP_eKUd43ZXv1HY4kMXDKb3H3jEXemVDaUUaL2S8Fw2JzuyiLp8q-a8Rgwlk7WMp769zLLtVHObe8mdISwYsp9U6JcgFtWhsRYd0QM9WG0WL25lJHZRetUJWCJHnDrMhjYW8TXWD5SGpka-Hmdd34r-PL364ARGI9jF-dD7CEHUnCxa_itN8BsawPnP5AFA0zQPxzckjBPZXdiNMhVxuqpMXuu4XO6ObmNzgn3IzByy5T7S2iIhlajViXKieWf6hWcqNMdasC7ie5yGgrIo9_hQeqLRxpWH7Hb7oLztr29nMSXr_sO_7ouK5fpTIwcBDaipKfYQZc7tHgxYF-kwB3GNG-ta48q52p5vYfxtO8-weWpQ9f71VOFkG2kQbX8gUckkfBpDX5YJz9bvywiEpFA_CYLdElSf14uIs1ksTaQplA2JHODc0T5EThiSMDG_9_OrKlIanFQ1qrzc-SCcPaRSbO6XSzjgk4x8YOhnYfPd63yE7NG8An4G2cJ_DEacJQfBKxQqGxuCfLbF3MYS_Jl5yY3aGsvFVlgvYBSAUQBWCfNwLRnK_U2Hk1wbD2nZFbSq1K6upNGiJTOoujTHeWXccr1c=w1920-h945?auditContext=forDisplay";

async function buscarUsuario() {
    const json = await AsyncStorage.getItem("@app:usuario");
    return json ? JSON.parse(json) : null;
}

export default () => {
    const navigation = useNavigation();
    const [nomeUsuario, setNomeUsuario] = useState("sem usuario");
    const [nivelUsuario, setNivelUsuario] = useState("0");
    const [xpUsuario, setXpUsuario] = useState("");
    
    useEffect(() => {
        buscarUsuario().then((usuario) => {
            console.log(usuario)
            if (usuario?.nome) {
                setNomeUsuario(usuario.nome);
            }
            if (usuario?.nivel) {
                setNivelUsuario(usuario.nivel);
            }
            if (usuario?.xp) {
                setXpUsuario(usuario.xp);
            }
        });
    }, []);

    return (
        <SafeAreaView style={styled.safeArea}>
            <View style={styled.userView}>
                <Image source={{ uri: userImage }} style={styled.iconUser} />
                <View style={styled.userDescription}>
                    <Text style={{ fontSize: 20, fontWeight: "bold", color: "white" }}>{nomeUsuario}</Text>
                    <Text style={{ fontSize: 20, fontWeight: "bold", marginTop: 10, color: "white" }}>{nivelUsuario}</Text>
                    <Text style={{ fontSize: 20, fontWeight: "bold", marginTop: 10, color: "white" }}>{xpUsuario}</Text>
                </View>
            </View>

            <TouchableOpacity style={styled.logOutButton} onPress={() => sair(navigation)}>
                <Text style={{ fontSize: 20, fontWeight: "bold" }}>Sair</Text>
            </TouchableOpacity>
        </SafeAreaView>
    );
};