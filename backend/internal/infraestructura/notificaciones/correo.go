// Package notificaciones implementa el puerto puertos.Notificador
// mandando correos reales por SMTP — en desarrollo, a Mailpit (Fase 8),
// que los atrapa en vez de reenviarlos a un destinatario real. Todo el
// paquete usa solo la librería estándar de Go (net/smtp, html/template):
// mandar un correo simple por SMTP no necesita ninguna dependencia
// externa.
package notificaciones

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"mime"
	"net/smtp"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// Correo implementa puertos.Notificador.
type Correo struct {
	host      string
	puerto    string
	remitente string
}

func NuevoCorreo(host, puerto, remitente string) Correo {
	return Correo{host: host, puerto: puerto, remitente: remitente}
}

// plantillaConfirmacion genera el cuerpo HTML del correo. Se usa
// html/template (no text/template ni concatenar strings a mano) porque
// escapa automáticamente cualquier campo que se imprima —el nombre del
// destinatario, la dirección, el nombre de un producto— antes de
// insertarlo en el HTML. Sin ese escape, alguien podría registrar un
// nombre de producto o una dirección de envío que contenga HTML/JavaScript
// y que se ejecutara en el cliente de correo de quien lo reciba: el mismo
// tipo de vulnerabilidad que una inyección XSS en una página web, aquí
// aplicada a un correo.
var plantillaConfirmacion = template.Must(template.New("confirmacion").Parse(`
<h2>¡Gracias por tu compra!</h2>
<p>Tu pedido <strong>{{.NumeroPedido}}</strong> fue confirmado.</p>
<table cellpadding="6" style="border-collapse: collapse; width: 100%;">
  <thead>
    <tr style="text-align: left; border-bottom: 1px solid #ccc;">
      <th>Producto</th>
      <th>Cantidad</th>
      <th>Precio</th>
    </tr>
  </thead>
  <tbody>
    {{range .Lineas}}
    <tr style="border-bottom: 1px solid #eee;">
      <td>{{.NombreProducto}}{{if .DescripcionVariante}} ({{.DescripcionVariante}}){{end}}</td>
      <td>{{.Cantidad}}</td>
      <td>{{.PrecioFormateado}}</td>
    </tr>
    {{end}}
  </tbody>
</table>
<p><strong>Total: {{.TotalFormateado}}</strong></p>
<p>Se enviará a: {{.Direccion.NombreDestinatario}}, {{.Direccion.Linea1}}, {{.Direccion.Ciudad}}, {{.Direccion.Pais}}</p>
`))

// datosPlantilla adapta entidades.Pedido a lo que la plantilla necesita
// (sobre todo, precios ya formateados como texto — la plantilla no debe
// hacer aritmética ni saber que los precios son centavos).
type datosPlantilla struct {
	NumeroPedido    string
	Lineas          []lineaPlantilla
	TotalFormateado string
	Direccion       entidades.DireccionEnvio
}

type lineaPlantilla struct {
	NombreProducto      string
	DescripcionVariante string
	Cantidad            int
	PrecioFormateado    string
}

func formatearCentavos(c entidades.Centavos) string {
	return fmt.Sprintf("$%d.%02d", c/100, c%100)
}

func (c Correo) NotificarPedidoConfirmado(ctx context.Context, pedido entidades.Pedido) error {
	datos := datosPlantilla{
		NumeroPedido:    pedido.NumeroPedido,
		TotalFormateado: formatearCentavos(pedido.Total),
		Direccion:       pedido.DireccionEnvio,
	}
	for _, linea := range pedido.Lineas {
		datos.Lineas = append(datos.Lineas, lineaPlantilla{
			NombreProducto:      linea.NombreProducto,
			DescripcionVariante: linea.DescripcionVariante,
			Cantidad:            linea.Cantidad,
			PrecioFormateado:    formatearCentavos(linea.Subtotal()),
		})
	}

	var cuerpo bytes.Buffer
	if err := plantillaConfirmacion.Execute(&cuerpo, datos); err != nil {
		return fmt.Errorf("generar cuerpo del correo: %w", err)
	}

	mensaje := construirMensaje(c.remitente, pedido.EmailContacto,
		fmt.Sprintf("Confirmación de tu pedido %s", pedido.NumeroPedido), cuerpo.String())

	// net/smtp.SendMail no acepta un context.Context (limitación de la
	// librería estándar: es una llamada bloqueante sin soporte de
	// cancelación) — Mailpit corre en local, así que el riesgo de que
	// esta llamada se cuelgue mucho tiempo es bajo. Para un proveedor de
	// correo real en producción, se envolvería con su propio cliente
	// HTTP (la mayoría ofrece una API HTTP, no solo SMTP), que sí respeta
	// el context de la petición.
	direccion := c.host + ":" + c.puerto
	if err := smtp.SendMail(direccion, nil, c.remitente, []string{pedido.EmailContacto}, mensaje); err != nil {
		return fmt.Errorf("enviar correo de confirmación del pedido %s: %w", pedido.NumeroPedido, err)
	}
	return nil
}

// construirMensaje arma un mensaje de correo válido a mano: cabeceras,
// una línea en blanco, y el cuerpo — es el formato exacto que espera el
// protocolo SMTP (RFC 5322). No hace falta ninguna librería para esto,
// es texto plano con un formato fijo.
//
// El asunto pasa por mime.QEncoding.Encode antes de escribirse: las
// cabeceras de un correo (RFC 5322) son estrictamente ASCII de 7 bits —
// un acento o una eñe escritos tal cual, sin codificar, no son inválidos
// a medias, son inválidos. La codificación "encoded-word" que arma
// QEncoding (`=?UTF-8?q?...?=`) es la forma estándar de meter texto UTF-8
// dentro de una cabecera ASCII; cualquier cliente de correo la reconoce y
// la vuelve a mostrar como texto normal. Sin esto, "Confirmación" se veía
// como "Confirmaci�n" en Mailpit — se detectó exactamente así, revisando
// el correo real capturado en la Fase 8.
func construirMensaje(de, para, asunto, cuerpoHTML string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", de)
	fmt.Fprintf(&b, "To: %s\r\n", para)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", asunto))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(cuerpoHTML)
	return b.Bytes()
}

var _ puertos.Notificador = Correo{}
