<p align="center"><img src="assets/demo.gif" alt="ARA 2064 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2064 logo" width="120"></p>

# ARA 2064 — Education Futures Planner

**Planejador de futuros com tutores de IA, salas de aula e credenciais — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2064/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 2064 planeja futuros da educação para uma escola ou rede: dados alunos, professores, horas de tutor de IA por aluno, orçamento, acesso a dispositivos e formação docente, ele calcula a razão aluno–professor, a cobertura do tutor, o tempo docente liberado de correções rotineiras, o custo por aluno versus orçamento, a lacuna de equidade, um placar de prontidão e uma implantação em três fases (piloto, escala, credenciais) com alertas honestos.

- Matemática de cobertura do tutor, tempo docente e custo por aluno
- Lacuna de equidade e prontidão com implantação piloto → escala → credenciais
- Interface de carteiras da sala, trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline e gráfico gerado pelo código

## Interface

![ARA 2064](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. O servidor escuta apenas em 127.0.0.1. (Go, standard library only)

```bash
./bin/ara2064 demo
./bin/ara2064 plan exemplo/school.json
./bin/ara2064 grafico assets/grafico.svg
./bin/ara2064 serve   # http://127.0.0.1:20640
make check
```

## Demo determinística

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
- `GET /api/demo` → o resultado da escola fixa da demo
- `POST /api/plan` → o JSON da sua escola; retorna placar, métricas, fases e alertas

## Testes

```bash
make check
```

Os testes cobrem o núcleo, a validação, a API JSON e a interface trilíngue (paridade de chaves EN/PT/ES e links dos READMEs).

## Privacidade

Tudo roda na sua máquina: sem nuvem, sem telemetria, sem requisições externas. Suas entradas nunca saem de 127.0.0.1.

## Limites honestos

Isto é um esboço de planejamento, não conselho de compra ou pedagogia: custos de licença e dispositivos são valores ilustrativos arredondados, ganhos de aprendizagem não são modelados nem prometidos e tutores de IA não substituem professores. Decisões sobre crianças, privacidade de dados e credenciais cabem a educadores, famílias e autoridades responsáveis; confira as regras locais antes de usar qualquer ferramenta em sala.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
