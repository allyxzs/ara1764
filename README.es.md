# ARA 1764 — Archery Score Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1764 logo" width="96">

**Puntúa las tandas, lee el grupo y mueve la mira con evidencia.**

## Qué hace

Laboratorio de tandas, agrupación y marcas de mira de tiro con arco. Puntúa las tandas, lee el grupo y mueve la mira con evidencia.
Interface: target face rings — dark premium dashboard, accent `#a78bfa`, fully trilingual (English by default, Português, Español).

## Demo sin conexión (salida real)

```console
$ ./bin/ara1764 demo
ARA 1764 — Archery Score Lab (demo, 2026-12-18)
70 m, 2 ends of 6 arrows
end 1: 56 points (avg 9.33)
end 2: 55 points (avg 9.17)
total 111/120 | average 9.25 | X count 2 | group radius 2.7 cm
group centre dx +2.2 cm, dy +0.1 cm | consistency 83/100
Shoot only at a proper range; sight moves are estimates from logged arrows.
```

Example input: [`exemplo/ends.json`](exemplo/ends.json)

```console
$ ./bin/ara1764 score exemplo/ends.json
$ ./bin/ara1764 grafico assets/grafico.svg
$ ./bin/ara1764 serve   # http://127.0.0.1:17640/
```

## Interfaz

![Interface](assets/print.png)

## Gráfico

![Chart](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+. Solo biblioteca estándar.

```console
$ make check
$ make serve
```

## API local

| Ruta | Descripción |
|---|---|
| `GET /` | Interfaz web trilingüe |
| `GET /api/health` | Comprobación de salud |
| `GET /api/demo` | Demo determinista sin conexión en JSON |
| `POST /api/score` | Cálculo principal desde un cuerpo JSON |

`GET /api/health` returns `{"ok":true,"agente":"ara1764","porta":17640}`.

## Pruebas

La interfaz trilingüe (EN por defecto, PT, ES; elección guardada en localStorage), el núcleo, la API local y el gráfico determinista están cubiertos por las pruebas.

```console
$ make test
$ make check
```

## Privacidad

Corre solo en `127.0.0.1:17640`. Sin cuenta, sin telemetría, sin red externa, cero dependencias: tus datos nunca salen de esta máquina.

## Límites honestos y seguridad

Solo ayuda de puntuación y mira. Dispara solo en un campo adecuado con parapeto seguro, sigue las órdenes del campo y la ley local, y nunca apuntes a algo que no pretendas alcanzar. Las sugerencias de mira son estimaciones de tus flechas registradas.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
