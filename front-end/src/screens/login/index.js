import { View,  TouchableOpacity, TextInput, Image, Modal, ActivityIndicator } from "react-native";
import Text from "../../../theme/components/Text";
import { SafeAreaView, } from "react-native-safe-area-context";
import { useNavigation } from "@react-navigation/native";
import Toast from "react-native-toast-message";
import { Feather } from "@expo/vector-icons"
import { useState } from 'react';
import styled from "./styled";

import * as Api from "../../../services/API"

export default () => {

    const [imagePassowrd, setImagePassowrd] = useState("eye-off");
    const [passowrdFild, setPassowrdFild] = useState("Teste1234");
    const [emailFild, setEmailFild] = useState("Teste@teste.com");
    const [seePassowrd, setSeePassowrd] = useState(true);
    const [loading, setLoading] = useState(false);

    const Navigator = useNavigation();

    const tosignUp = () => {
        Navigator.navigate("signup");
    }

    async function handleLoginButtonClick() {
        if (emailFild != '' && passowrdFild != '') {
            setLoading(true)
            try {
                let reqLogin = await Api.UserSingIn(emailFild.trim().toLocaleLowerCase(), passowrdFild.trim())
                console.log(reqLogin);
                if (Object.keys(reqLogin)[0] == 'error') {
                    Toast.show({
                        type: 'error',
                        text1: 'Email ou senha invalido'
                    })
                } else {
                    Navigator.replace("tabsRouts");
                }
            } catch (error) {
                console.log(error)
                Toast.show({
                    type: 'error',
                    text1: error.message
                })
            } finally {
                setLoading(false)
            }
        } else {
            Toast.show({
                type: 'info',
                text1: "Preencha todos os campos",
            });
        }
    }

    const visibiliyPassowrd = () => {
        if (!seePassowrd) {
            setImagePassowrd("eye-off")
        } else {
            setImagePassowrd("eye")
        }
        setSeePassowrd(!seePassowrd)
    }

    return (
        <SafeAreaView style={styled.safeArea}>
            <View style={styled.inputArea}>
                <Image 
                    style={{ width: 128, height: 128, alignSelf: 'center', marginBottom: 20 }} 
                    source={{uri: "https://github.com/rafael9577/discoveryRural/blob/main/front-end/assets/logoDiscoveryRuralWhite.png?raw=true"}} 
                /> 
                
                <View style={styled.singInPut}>
                    <TextInput 
                        style={styled.textInput}
                        placeholder="Digite seu login/Email"
                        placeholderTextColor='#5E6737'
                        value={emailFild}
                        onChangeText={t => setEmailFild(t)}
                    />
                </View>
                
                <View style={styled.singInPut}>
                    <TextInput 
                        style={styled.textInput}
                        placeholder="Digite sua Senha"
                        placeholderTextColor='#5E6737'
                        value={passowrdFild}
                        secureTextEntry={seePassowrd}
                        onChangeText={t => setPassowrdFild(t)}
                    />
                    <TouchableOpacity style={{ marginRight: 15 }} onPress={visibiliyPassowrd}>
                        <Feather name={imagePassowrd} size={20} color="#0A5133"/>
                    </TouchableOpacity>
                </View>
                
                <Text style={styled.forgotPassowrd}>Esqueci a senha</Text>
                
                <TouchableOpacity style={styled.custtomButton} onPress={handleLoginButtonClick} activeOpacity={0.8}>
                    <Text style={styled.customButtontext}>Login</Text>
                </TouchableOpacity>
            </View>
        
            <View>
                <TouchableOpacity onPress={tosignUp} style={styled.singMessageButto}>
                    <Text style={styled.singMessageButtonText}>Ainda não possui uma conta?</Text>
                    <Text style={styled.singMessageButtonTextBold}>Cadastre-se</Text>
                </TouchableOpacity>    
            </View>

            {loading && (
                <View style={styled.loadingOverlay}>
                    <ActivityIndicator size={'large'} color="#A7F3D0" />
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