# cuni task

Показывает детальную информацию о конкретном задании: статус, оценку, дедлайн, ревьюера, ссылку на решение.

## Использование

```bash
cuni task <task-id>
```

ID задачи можно найти в выводе `cuni deadlines` или `cuni grades`.

## Пример

```
$ cuni task 1536681
Task: ДЗ 3. Неделя 8.
Course: Разработка на языке программирования Go
Theme: Неделя 8: Контексты. Часть 2
Link: https://my.centraluniversity.ru/learn/courses/view/actual/1/themes/2/longreads/3

State:    IN PROGRESS
Score:    9/10
Activity: Домашние задания (40%)

Deadline: 23 Apr 2026 19:00 (2d 1h left)
Started:  29 Mar 2026 13:14
Submitted: 09 Apr 2026 18:41
Rejected: 20 Apr 2026 06:40

Reviewer: Владислав Ханнанов (v.khannanov@centraluniversity.ru)
Solution: https://git.culab.ru/.../merge_requests/1

Late days balance: 28
```

## Что показывается

- **State** — текущий статус (TODO, IN PROGRESS, SUBMITTED, DONE, FAILED)
- **Score** — текущая оценка / максимум
- **Activity** — тип активности и вес в итоговой оценке
- **Deadline** — дедлайн и сколько времени осталось
- **Timeline** — когда начато, отправлено, отклонено, оценено
- **Reviewer** — кто проверяет, с email
- **Solution** — ссылка на ваш MR / решение
- **Late days** — сколько late days осталось на балансе

## Скачать задание

```bash
cuni task download <task-id> --dir ./hw          # уже начатое задание
cuni task download <task-id> --dir ./hw --start  # начать и скачать
```

Сохраняет в `<dir>/<task-id>-<название>/` текст (`task.md`), вложения и, если есть,
уже отправленное решение (`solution/`). Пока задание не начато, LMS скрывает текст
и файлы. Без `--start` команда откажет, ничего не меняя; с `--start` нажмёт
«Начать задание» (задание перейдёт в «В работе»).

## Сохранить решение

```bash
cuni task submit <task-id> --file report.pdf --file solution.zip
cuni task submit <task-id> --url https://git.example.com/me/hw5
```

Загружает файлы и сохраняет их, и/или ссылку, как решение («Сохранить решение»).
Новое решение **целиком заменяет** прежнее, поэтому передавайте все файлы сразу;
менять решение можно до дедлайна. Для не начатого, оценённого и проваленного
задания команда откажет.

## MCP

Те же действия доступны тулами `download_task` (`start=true` для старта) и
`submit_task_solution` (обязательно `confirm=true`). Ссылка на задание также есть
в `get_task`, `list_deadlines` и `get_course_structure`.
