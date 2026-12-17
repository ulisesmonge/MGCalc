# Historial de prompts

Prompts usados con Claude Code durante el proyecto, en orden y con su texto original.

## 1. Diseño inicial

```text
Lee REQUIREMENTS.md. No escribas código todavía, dame lo siguiente:
El contrato de la api. Endpoint, método, requests, response, códigos de error.
La estructura de carpetas para el frontend y backend.
Lista de casos de prueba que necesitaremos, bordes incluidos.
Las decisiones a tomar, con lo que me recomiendas y distintas opciones.
Además de los requisitos del archivo, la calculadora tiene que ser accesible para usuarios con lector de pantalla. Operable con teclado, labels en los campos, landmarks en la página, y que se anuncien de forma directa los resultados o errores.
```

## 2. Entorno y ajuste de accesibilidad

```text
Instala los 2 con winget, y muéstrame la salida. No continuaremos hasta que el entorno esté correctamente instalado. Añade a un archivo PROMPTS.md el prompt inicial y cada promt por bloque para llevar un historial completo. Para la accesibilidad, los errores de campo van con foco y aria-describedby, sin role="alert". El role="alert" solo para el error general, el que no pertenece a un campo. Aún no escribas código, solo instala, verifica y espera a que yo confirme que estén instalados con go version y node -v
```

## 3. Backend con las cuatro operaciones obligatorias

```text
Escribe el backend con las 4 operaciones obligatorias y sus pruebas. Sin potencia, Raíz ni porcentaje por ahora, aplica los ajustes de accesibilidad que acordamos, corre los tests y muestra la salida completa. Si pasan haz el commit, agrega a PROMPTS.md este prompt con lo que cambiaste con respecto a tu diseño.
```

### Cambios respecto al diseño

- **Operaciones:** solo `add`, `subtract`, `multiply` y `divide`. `power`, `sqrt` y `percentage` devuelven `INVALID_OPERATION`.
- **Operandos:** siempre son exactamente 2. El número variable de operandos llegará con `sqrt`.
- **Códigos de error:** `NEGATIVE_SQUARE_ROOT` y `UNDEFINED_RESULT` no existen todavía, porque solo los producen las operaciones pospuestas.
- **Accesibilidad:** el backend solo aporta la distinción entre errores. Con `field` apuntando a un operando, el error es de campo (foco y `aria-describedby`). Sin `field`, es general (`role="alert"`). El foco y los atributos ARIA se implementarán en el frontend.
- **Valores de `field` que el diseño no detallaba:** `operation` si falla la operación, y `operands` si falla la lista completa.
- **`operands` que no es una lista:** devuelve `INVALID_OPERAND`.
- **Dirección del servidor:** se configura con `ADDR` y por defecto es `localhost:8080`, accesible solo desde el propio equipo. Docker necesitará `ADDR=:8080`.

## 4. Frontend

```text
Sí, el frontend
```

### Cambios respecto al diseño

- **Operaciones:** solo las cuatro que ya ofrece el backend, siempre con dos campos.
- **Enter dentro de un campo inválido:** el foco sale del campo y vuelve a los 50 ms, para que el lector pueda leer el error sin usar `role="alert"`.
- **Números negativos:** la frase para lectores de pantalla dice "negative 5", porque muchos lectores omiten el guion.
- **Resultado:** la operación se muestra con los números tal como se escribieron. Solo se redondea el resultado.
- **Errores del cliente:** `NETWORK_ERROR`, `TIMEOUT` (10 s) e `INVALID_RESPONSE` se muestran como errores generales.
- **Pruebas de accesibilidad:** usan `axe-core` directamente. El contraste se revisó en un navegador real, porque jsdom no puede medirlo.

## 5. README y reporte de cobertura

```text
Ahora vamos con el readme y el reporte de cobertura, son los 2 obligatorios restantes. Readme en inglés con instalación, como correr frontend, backend, ejemplos de llamadas a la api, decisiones de diseño con sus razones. Incluye que fue probado con NVDA de forma exitosa y lo testeado. El reporte va en docs/coverage-report.md con las salidas reales de go test -cover y de las pruebas del frontend. No inventes porcentajes, usa la salida real.
```

## 6. Detalle de las pruebas con NVDA

```text
Ya cerré esa terminal. Para el readme. NVDA se mueve correctamente con tab por los controles. Enter ejecuta el cálculo y lo anuncia correctamente, ej. 10 divided by 5 equals 2. En el caso de dividir entre 0 anuncia que no se puede y mueve el foco al segundo cuadro de manera correcta, y el error general también se anuncia con el backend apagado.
```

## 7. Cierre: cobertura y pruebas del servidor

La ruta personal del punto 2 se omite aquí a propósito.

```text
Vamos a cerrar. Tres cosas:

1. El reporte de cobertura no reproduce: el total del backend dice 78.8% y da 72.1%, y httpapi dice 95.6% y da 95.8%. Corre los comandos exactos que documentaste, pega la salida real y corrige los números. Si el total no lo puedes reproducir, quita esa fila.
2. En docs/coverage-report.md línea 70 aparece mi ruta personal [ruta omitida]. Quítala.
3. Agrega pruebas a cmd/server: extrae la construcción del servidor a una función que devuelva *http.Server y prueba ADDR, los timeouts y un smoke test con httptest. Sube el total real del backend.

Después corre todo otra vez, actualiza el reporte con los números nuevos, haz commit y push
```

### Cambios respecto a lo pedido

- **Cobertura anterior:** los comandos documentados volvieron a dar 78.8% y 95.6% en este equipo. No se pudo reproducir 72.1% ni 95.8%.
- **Pruebas adicionales:** `run` recibe ahora un contexto, para probar también el arranque, el apagado y un puerto ocupado. Con solo las pruebas pedidas, `cmd/server` quedaba en 5.0%.

## 8. Versión y comandos en el reporte

```text
Muy bien. Junto a la tabla pon la versión de Go y el el comando exacto con el que se generó. La ruta personal puedes dejarla ahí.
```

## 9. Captura de la app

```text
OK, commitea y push. Luego toma una captura de un cálculo hecho en la app y agrégala al readme.
```

## 10. Subida de la captura

```text
Sí, súbela
```

## 11. Operaciones opcionales

```text
Agrega las tres operaciones opcionales: potencia, raíz cuadrada y porcentaje, respetando el contrato ya diseñado (power con base y exponente, sqrt con un operando, percentage como a % de b).

Primero el backend: la matemática, los códigos de error que ya estaban definidos (NEGATIVE_SQUARE_ROOT, UNDEFINED_RESULT, RESULT_OUT_OF_RANGE) y sus pruebas, con los casos borde que ya habías listado: 0^0=1, 0^-1, (-8)^0.5, raíz de -1, y desbordamiento. Commit cuando pasen.

Después el frontend: el número de campos y las etiquetas cambian según la operación, sin perder el foco ni dejar campos huérfanos. Pruebas y commit aparte.

No toques nada de lo que ya funciona. Actualiza README y el reporte de cobertura con los números nuevos.
```

### Decisiones no detalladas en el diseño

- **Prueba retirada:** la que exigía que `power` devolviera `INVALID_OPERATION`, porque ahora es válida. Las demás pruebas existentes siguen sin cambios.
- **Porcentaje:** si el producto intermedio desborda pero el resultado cabe, se calcula igualmente.
- **Segundo valor:** se oculta con la raíz cuadrada, no se valida y reaparece al volver a otra operación.
- **Cambio de operación con un cálculo pendiente:** la respuesta se descarta, porque podría señalar un campo que ya no existe. También se aplica a las cuatro operaciones anteriores.
- **Base negativa:** se muestra entre paréntesis, `(-2) ^ 2 = 4`.

## 12. Prueba con NVDA de las operaciones nuevas

```text
Ya le hice push. Ya lo probé con NVDA, y los campos aparecen y desaparecen como deberían al cambiar la operación.
```

## 13. Más detalle de la prueba con NVDA

```text
Sí, el de -1 si lo lee, que no se puede con números negativos, lo cual es esperaba. En los exponentes si dice del negativo como tal
```

## 14. Corrección de los errores de potencia

```text
Corrige dos cosas, sin tocar nada más.

1. En el README, donde dice que una base negativa con exponente fraccionario no tiene resultado real, eso no es una regla matemática: la raíz cúbica de -8 sí es -2. La limitación es de math.Pow, que devuelve NaN. Reescríbelo como limitación de la implementación.

2. 0^-1 devuelve UNDEFINED_RESULT, pero matemáticamente es 1/0, o sea una división entre cero. Cámbialo a DIVISION_BY_ZERO para que sea consistente con el resto de la API, actualiza las pruebas y el reporte de cobertura.
```

## 15. Mensajes de UNDEFINED_RESULT

```text
Sí, puedes ajustarlos
```

## 16. Commit y push

```text
Commitea todo y hazle push
```
