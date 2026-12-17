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
