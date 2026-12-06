import { execSync } from 'node:child_process';
import { chmodSync, copyFileSync, existsSync, mkdirSync, readdirSync, statSync } from 'node:fs';
import { homedir, platform } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const raiz = dirname(fileURLToPath(import.meta.url));
const app = existsSync(join(raiz, 'app.json')) ? raiz : join(raiz, 'front-end');
const windows = platform() === 'win32';
const rapido = process.argv.includes('--rapido');
const pastaAndroid = join(app, 'android');
const pastaApk = join(pastaAndroid, 'app', 'build', 'outputs', 'apk', 'release');
const saida = join(app, 'dist');

function falhar(mensagem) {
  console.error('\n[ERRO] ' + mensagem + '\n');
  process.exit(1);
}

function lerSaida(comando) {
  try {
    return execSync(comando, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
  } catch {
    return null;
  }
}

function versaoJava() {
  const texto = lerSaida('java -version 2>&1');
  const m = texto && texto.match(/version "(\d+)(?:\.(\d+))?/);
  if (!m) return null;
  const maior = Number(m[1]);
  return maior === 1 ? Number(m[2]) : maior;
}

function acharSdk() {
  const candidatos = [
    process.env.ANDROID_HOME,
    process.env.ANDROID_SDK_ROOT,
    process.env.LOCALAPPDATA && join(process.env.LOCALAPPDATA, 'Android', 'Sdk'),
    join(homedir(), 'Android', 'Sdk'),
    join(homedir(), 'Library', 'Android', 'sdk'),
  ];
  return candidatos.find((c) => c && existsSync(c)) || null;
}

function executar(comando, cwd, extra = {}) {
  console.log('\n> ' + comando);
  execSync(comando, { cwd, stdio: 'inherit', env: { ...process.env, ...extra } });
}

if (!existsSync(join(app, 'app.json'))) {
  falhar('app.json nao encontrado. Coloque este arquivo na pasta front-end (ou na raiz do repositorio).');
}

if (Number(process.versions.node.split('.')[0]) < 20) {
  falhar('Node ' + process.versions.node + ' e antigo. Instale o Node 22 em https://nodejs.org');
}

const java = versaoJava();
if (!java) {
  falhar('Java nao encontrado. Instale o JDK 21 (Linux: sudo apt install openjdk-21-jdk | Windows: https://adoptium.net).');
}
if (java < 17) {
  falhar('JDK ' + java + ' e antigo demais. Use o JDK 17 ou 21.');
}

const sdk = acharSdk();
if (!sdk) {
  falhar('Android SDK nao encontrado. Instale o Android Studio ou defina a variavel ANDROID_HOME apontando para o SDK.');
}
if (!existsSync(join(sdk, 'licenses'))) {
  console.warn('\n[AVISO] Licencas do Android SDK ainda nao aceitas. Se o build falhar por isso, rode: sdkmanager --licenses');
}

const ambiente = { ANDROID_HOME: sdk, ANDROID_SDK_ROOT: sdk };

try {
  executar('npm install', app);

  if (rapido && existsSync(pastaAndroid)) {
    console.log('\nModo rapido: reaproveitando a pasta android existente.');
  } else {
    executar('npx expo prebuild --platform android --clean --no-install', app, { ...ambiente, CI: '1' });
  }

  if (!windows) chmodSync(join(pastaAndroid, 'gradlew'), 0o755);
  executar((windows ? 'gradlew.bat' : './gradlew') + ' assembleRelease', pastaAndroid, ambiente);
} catch {
  falhar('Um dos comandos acima falhou. Leia a saida logo acima desta mensagem para ver o motivo.');
}

const apks = existsSync(pastaApk) ? readdirSync(pastaApk).filter((f) => f.endsWith('.apk')) : [];
if (apks.length === 0) {
  falhar('O build terminou mas nenhum APK foi encontrado em ' + pastaApk);
}

mkdirSync(saida, { recursive: true });
const destino = join(saida, 'DiscoveryRural.apk');
copyFileSync(join(pastaApk, apks[0]), destino);
console.log('\nPronto: ' + destino + ' (' + (statSync(destino).size / 1048576).toFixed(1) + ' MB)');
