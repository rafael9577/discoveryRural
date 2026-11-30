// Centro aproximado do Campus Sede da UFRPE (Dois Irmãos - Recife/PE)
export const CENTRO_UFRPE = {
  latitude: -8.0150,
  longitude: -34.9498,
  latitudeDelta: 0.014,
  longitudeDelta: 0.012,
};

// Polígono que delimita o perímetro da UFRPE Sede
export const POLIGONO_UFRPE_SEDE = [
  { latitude: -8.0115, longitude: -34.9512 }, // Noroeste (Reioria)
  { latitude: -8.0080, longitude: -34.9455 }, // Norte (Mata de dois-irmaos)
  { latitude: -8.0118, longitude: -34.9428 }, // Nordeste (Apipucos)
  { latitude: -8.0165, longitude: -34.9425 }, // Leste (Vila dos Servidores)
  { latitude: -8.0205, longitude: -34.9430 }, // Sudeste (CEAGRI)
  { latitude: -8.0215, longitude: -34.9480 }, // Sul (CEAGRI / Zootecnia)
  { latitude: -8.0230, longitude: -34.9563 }, // Sudoeste (Zootecnia)
  { latitude: -8.0175, longitude: -34.9540 }, // Oeste (Manuel medeiros)
];

// Limites retangulares para travar o arrasto da câmera na UFRPE Sede
export const LIMITES_CAMERA_UFRPE = {
  northEast: { latitude: -8.0080, longitude: -34.9415 },
  southWest: { latitude: -8.0228, longitude: -34.9580 },
};

// Limites levemente expandidos ao sul apenas quando o filtro de UPA estiver ativo
export const LIMITES_CAMERA_COM_UPA = {
  northEast: { latitude: -8.0080, longitude: -34.9415 },
  southWest: { latitude: -8.0315, longitude: -34.9595 },
};

// Verifica se um ponto (latitude, longitude) está dentro do polígono da UFRPE Sede
export const pontoDentroDaUFRPE = (latitude, longitude) => {
  let dentro = false;
  for (let i = 0, j = POLIGONO_UFRPE_SEDE.length - 1; i < POLIGONO_UFRPE_SEDE.length; j = i++) {
    const xi = POLIGONO_UFRPE_SEDE[i].latitude;
    const yi = POLIGONO_UFRPE_SEDE[i].longitude;
    const xj = POLIGONO_UFRPE_SEDE[j].latitude;
    const yj = POLIGONO_UFRPE_SEDE[j].longitude;

    const intersecta =
      yi > longitude !== yj > longitude &&
      latitude < ((xj - xi) * (longitude - yi)) / (yj - yi) + xi;

    if (intersecta) dentro = !dentro;
  }
  return dentro;
};

// Garante que o centro da câmera nunca escape da caixa limite
export const restringirCentroCamera = (region, limites) => {
  const lat = Math.min(Math.max(region.latitude, limites.southWest.latitude), limites.northEast.latitude);
  const lng = Math.min(Math.max(region.longitude, limites.southWest.longitude), limites.northEast.longitude);
  return { ...region, latitude: lat, longitude: lng };
};