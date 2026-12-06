import { NavigationContainer } from '@react-navigation/native';
import MainStack from './src/navigation/MainStack';
import { AcessibilidadeProvider } from './theme/AcessibilidadeContext';
import ControleFonte from './theme/ControleFonte';

export default function App() {
  return (
    <AcessibilidadeProvider>
      <NavigationContainer>
        <MainStack />
        <ControleFonte />
      </NavigationContainer>
    </AcessibilidadeProvider>
  );
}