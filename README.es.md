<p align="center"><img src="assets/demo.gif" alt="ARA 2064 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2064 logo" width="120"></p>

# ARA 2064 — Education Futures Planner

**Planificador de futuros con tutores de IA, aulas y credenciales — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2064/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 2064 planifica futuros de la educación para una escuela o red: dados estudiantes, docentes, horas de tutor de IA por estudiante, presupuesto, acceso a dispositivos y formación docente, calcula la razón estudiante–docente, la cobertura del tutor, el tiempo docente liberado de correcciones rutinarias, el coste por estudiante frente al presupuesto, la brecha de equidad, una puntuación de preparación y un despliegue en tres fases (piloto, escala, credenciales) con alertas honestas.

- Matemática de cobertura del tutor, tiempo docente y coste por estudiante
- Brecha de equidad y preparación con despliegue piloto → escala → credenciales
- Interfaz de pupitres del aula, trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión y gráfico generado por el código

## Interfaz

![ARA 2064](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. El servidor escucha solo en 127.0.0.1. (Go, standard library only)

```bash
./bin/ara2064 demo
./bin/ara2064 plan exemplo/school.json
./bin/ara2064 grafico assets/grafico.svg
./bin/ara2064 serve   # http://127.0.0.1:20640
make check
```

## Demo determinista

```text
ARA 2064 - Education Futures Planner (demo, 2026-12-18)
{
  "agente": "ara2064",
  "score": 80.9,
  "band": "scale_ready",
  "students_per_teacher": 20,
  "tutor_coverage_pct": 71.7,
  "teacher_hours_freed_week": 112,
  "cost_per_student_year": 161.8,
  "equity_gap_pct": 14,
  "metrics": [
    {
      "key": "ratio",
      "value": 20,
      "pct": 92,
      "display": "20.0"
…
```

## API JSON local

- `GET /api/health` → `{"ok":true,"agente":"ara2064","porta":20640}`
- `GET /api/demo` → el resultado de la escuela fija de la demo
- `POST /api/plan` → el JSON de tu escuela; devuelve puntuación, métricas, fases y alertas

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo, la validación, la API JSON y la interfaz trilingüe (paridad de claves EN/PT/ES y enlaces de los README).

## Privacidad

Todo corre en tu máquina: sin nube, sin telemetría, sin peticiones externas. Tus datos nunca salen de 127.0.0.1.

## Límites honestos

Esto es un esbozo de planificación, no consejo de compra ni pedagogía: los costes de licencias y dispositivos son cifras ilustrativas redondeadas, las ganancias de aprendizaje no se modelan ni se prometen y los tutores de IA no sustituyen a los docentes. Las decisiones sobre menores, privacidad de datos y credenciales corresponden a educadores, familias y autoridades responsables; revisa las normas locales antes de usar cualquier herramienta en el aula.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
