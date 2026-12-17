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
