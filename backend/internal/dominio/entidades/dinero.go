package entidades

// Centavos representa una cantidad de dinero como un número entero de
// centavos de dólar (la moneda única del proyecto, decidida en la Fase 0).
// $19.99 se guarda como Centavos(1999).
//
// Nunca se usa float64 para dinero. Los números de punto flotante no
// pueden representar exactamente casi ningún valor decimal (0.1 en binario
// es una fracción periódica, igual que 1/3 en decimal), así que sumar
// muchos precios en float64 acumula pequeños errores de redondeo. Con
// suficientes operaciones, "$10.00" puede terminar guardado como
// "9.999999999998" o "10.000000000002" — y en un sistema de cobros eso es
// dinero real mal contado, no un detalle cosmético. Los enteros no tienen
// ese problema: sumar centavos siempre da un resultado exacto.
type Centavos int64
