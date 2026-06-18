# Публикация на GitHub — полная инструкция

Репозиторий: **https://github.com/venkurs/osint-dominion**

## Что уже готово

- MIT-лицензия, CONTRIBUTING, SECURITY, CHANGELOG
- GitHub Actions CI (Go, Rust, frontend, docker compose)
- Dependabot, issue templates, PR template
- `.env.example` без секретов
- `.gitignore` — `.env` и ключи не попадут в git

## Шаг 1. Проверка локально

```bash
cd "/home/veroyatnost/Рабочий стол/OSINT/osint-dominion"

cp .env.example .env
# отредактируй пароли в .env

make go-test
make rust-test
docker compose config --quiet
```

## Шаг 2. Создай репозиторий на GitHub

1. Открой https://github.com/new
2. Repository name: `osint-dominion`
3. Visibility: Public (или Private)
4. **Не** ставь галочки «Add README», «Add .gitignore», «Choose a license» — всё уже в проекте
5. Create repository

## Шаг 3. Первый коммит и push

```bash
cd "/home/veroyatnost/Рабочий стол/OSINT/osint-dominion"

git add -A
git status
# убедись: нет .env, нет secrets/, нет node_modules

git commit -m "Initial release: OSINT Dominion 0.2.0"

git remote add origin git@github.com:venkurs/osint-dominion.git
# или HTTPS:
# git remote add origin https://github.com/venkurs/osint-dominion.git

git push -u origin main
```

Если `main` ещё нет:

```bash
git branch -M main
git push -u origin main
```

## Шаг 4. Настройки репозитория на GitHub

**About** (справа на главной странице репо):

- Description: `Self-hosted OSINT investigation platform — collectors, graph, agents, dashboard`
- Topics: `osint`, `golang`, `nextjs`, `neo4j`, `langgraph`, `security`, `investigation`

**Settings → General → Features:**

- Issues: включить
- Discussions: по желанию

**Settings → Secrets and variables → Actions** — только если будешь деплоить из CI (пока не нужно).

**Settings → Security → Private vulnerability reporting** — включить.

## Шаг 5. Проверка CI

После push открой:

https://github.com/venkurs/osint-dominion/actions

Все jobs (go, rust, frontend, compose-validate) должны стать зелёными. Если frontend падает — локально:

```bash
cd frontend && npm ci && npm run build
```

## Шаг 6. Релиз (опционально)

```bash
git tag -a v0.2.0 -m "OSINT Dominion 0.2.0 — initial public release"
git push origin v0.2.0
```

На GitHub: **Releases → Draft a new release** → выбери тег `v0.2.0`, опиши изменения из CHANGELOG.md.

## Шаг 7. Клонирование на другой машине

```bash
git clone https://github.com/venkurs/osint-dominion.git
cd osint-dominion
cp .env.example .env
make bootstrap
make migrate
make api
```

## Что не коммитить

| Файл | Почему |
|------|--------|
| `.env` | пароли и API-ключи |
| `secrets/` | ключи |
| `data/` | данные расследований |
| `frontend/node_modules/` | ставится через npm |
| `target/` | артефакты Rust |

## SSH-ключ (если push не работает)

```bash
ssh-keygen -t ed25519 -C "your@email.com"
cat ~/.ssh/id_ed25519.pub
```

Добавь ключ: GitHub → Settings → SSH and GPG keys → New SSH key.

## Обновление репозитория после изменений

```bash
git add -A
git commit -m "описание изменения"
git push
```

## Полезные ссылки

- Репозиторий: https://github.com/venkurs/osint-dominion
- CI: https://github.com/venkurs/osint-dominion/actions
- Issues: https://github.com/venkurs/osint-dominion/issues

---

**Автор репозитория:** [@venkurs](https://github.com/venkurs)
