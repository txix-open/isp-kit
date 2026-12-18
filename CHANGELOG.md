## v1.79.1
* Добавлено поле `DeliveryTimeoutSec` в `kafkax.PublisherConfig` — максимальное время жизни записи от постановки в очередь до подтверждения (по умолчанию 25 секунд)
## v1.79.0
* Добавлены хелперы `cluster.RequireUserPermission` и `cluster.GetRequiredUserPermission` — декларация и чтение требуемого пользовательского права в `EndpointDescriptor` (хранится в `Extra` под ключом `cluster.RequiredUserPermission`, аналог `RequireAdminPermission`/`GetRequiredAdminPermission`)
## v1.78.0
* Поля `Password` встроенных конфигурационных структур `dbx.Config`, `kafkax.Auth`, `grmqx.Connection`, `stompx.ConsumerConfig`, `stompx.PublisherConfig` и поле `kafkax.TLS.PrivateKey` помечены тегом `schemaGen:"sensitive"` — в схеме конфигурации модуля на этих полях генерируется `x-sensitive: true` (обязательная ссылка на переменную типа SECRET)
## v1.77.1
* Добавлен новый кастомный генератор схемы для экспортируемых в UI полей и для полей с обязательной ссылкой на переменную с типом SECRET
## v1.77.0
* log: разбиение больших JSON-записей на части — части несут `logPackageId`/`logPackageIndex`/`logPackageTotal`, `level`/`ts`/`requestId` и исходные имена полей, включается через `LOGS.SPLIT.ENABLE`/`LOGS.SPLIT.MAXLINEKB` (по умолчанию выключено)
## v1.76.0
* Добавлен локальный ключ конфигурации `moduleLeaderMode` и поле `cluster.BackendDeclaration.ModuleLeaderMode` — режим выбора лидера модуля, объявляемый модулем в `MODULE:READY` (`REQUEST_ELECTION`, зарезервированы значения `IM_LEADER` и `IM_FOLLOWER`)
* Добавлено поле `cluster.AddressConfiguration.IsModuleLeader` — факт лидерства экземпляра в `{module}_MODULE_CONNECTED` и `CONFIG:SEND_ROUTES_*`; отправляется явно, для standby-экземпляра `false`
* Содержимое подтверждения `MODULE:READY` клиентом не разбирается — текст подтверждения используется только как диагностика
* Обновлены зависимости
* Обновление `github.com/txix-open/validator/v10`: текст сообщения `max` для слайсов — `must contain at most N item` вместо `must contain at maximum N item`
## v1.75.0
* Добавлено подключение к кафке без авторизации - `NO_AUTH`
* Исправлено построение mTLS (пара клиентского сертификата и закрытого ключа) в `kafkax`
## v1.74.2
* Удалёна проверка на наличие `valid` тега в `Test` и метод `FindTag` (пакет `test/rct`)
## v1.74.1
* Добавлена опция `LogBody` для метода `LogWithOptions` в пакете `http/httpclix`
* Обновлены зависимости
## v1.74.0
* Добавлен метод `SendModuleReady` в `cluster.Client` для ручного уведомления `isp-config-service` о готовности модуля c обновленными эндпоинтами
## v1.73.0
* В `cluster` и `bootstrap` вместо прямого списка `[]EndpointDescriptor` используется интерфейс `EndpointsResolver` для динамического получения эндпоинтов модуля
* Добавлен хелпер `cluster.Endpoints(...)` для статического списка эндпоинтов
## v1.72.0
* Добавлен пакет `errors` с функциями на основе стандартных пакетов Go `errors` и `fmt`
* Добавлены методы `New`, `Errorf`, `WithMessage`, `WithMessagef` для замены методов из `github.com/pkg/errors`
## v1.71.2
* `test.New` теперь принимает более общий `testing.TB`, а не `*testing.T`
## v1.71.1
* Обновлены зависимости
## v1.71.0
* Добавлен модуль `codec` для кодирования/декодирования payload, добавлена реализация codec'а - `zstd`.
* Добавлены мидлвары для кодирования запросов в http и grpc серверах.
* Добавлены мидлвары для декодирования ответов в http и grpc серверах.
* Добавлена возможность декодирования ответов в http и grpc клиентах.
* Добавлена возможность кодирования запросов в http и grpc клиентах.
* Добавлены мидлвары для кодирования/декодирования сообщений в очереди rmq.
## v1.70.0
* Повышение версии
## v1.69.0
* Для vhost rabbitmq убрана необходимость экранировать слэши в начале имени виртуального хоста
## v1.68.0
* Для пула подключений к БД (модуль `db` и все его wrapper'ы) теперь используется `pgx_pool`
* Добавлены метрики для `pgx_pool`
## v1.67.3
* Добавлена версия `NewWithRequestAndResponse` для `endpoint/v2` — поддержка сигнатуры `func(ctx context.Context, r *http.Request) (Res, error)`
## v1.67.2
* обновлены завимисоти
* для `sentry` исправлена потеря обратной совместимости (`Event.Extra` -> `Event.Tags`)
## v1.67.1
* Добавлен функционал rabbit клиента:
  * Инспекция очереди
  * Удаление очереди с инспекцией
## v1.67.0
* Добавлена Godoc документация
## v1.66.4
* Добавлен функционал удаления очередей для rmq клиента
## v1.66.3
* Добавлена опция `LogCombined` объединяющая логи `request` и `response` для `hhtpclix.LogConfigToContext`
* Добавлена middleware `LogWithOptions` в пакет `grpc/client`  принимающая опции `WithLogBody`, `WithLogResponseBody`, `WithLogRequestBody`, `WithCombinedLog`
## v1.66.2
* Добавлено поле `bodySize` в логи:
  * `rmq client: consume message`, `rmq client: publish message`
  * `kafka consumer: consume message`, `kafka client: publish message`
  * `stomp client: consume message`, `stomp client: publish message`
## v1.66.1
* Изменено логирование Result для `kafkax`, `stompx`, `grmqx`:
  * При Requeue и Retry, если не предоставлена ошибка, то тип логов Debug.
* `kafkax` при Nothing обработка сообщения прекращается.
## v1.66.0
* Добавлен мьютекс в cluster при обновлении конфига
* Добавлено поле eventId в логи для трассировки событий
* Добавлены функции UpsertContextField, FromContext и CopyValues для работы с полями лога в контексте
## v1.65.2
* для конфигурации `kafkax` `auth` теперь может быть не заполнено
## v1.65.1
* для паблишера `rabbitMq` добавлен лог при реконнекте
## v1.64.11
* Для http теперь в зависимоси от `StatusCode` выводится соотвествующий уровень логирования: 400 -> warn, 500 -> error
## v1.64.10
* файл свагера отдается как `application/json` без экранирования
## v1.64.9
* файл свагера отдается как `application/yaml` без экранирования
## v1.64.8
* Добавлен модуль `common_endpoints`:
  * Добавлен эндпоинт `"basePath" + "/swagger"` для отдачи swagger-документации в формате base64-encoded (`HTTP` и `gRPC`)
* Добавлен тип транспорта в `bootstrap`
* Добавлен `httpMethod` в описание `endpoint`'а
## v1.64.7
* Добавлено декодирование заголовка `x-application-name` из base64
## v1.64.6
* Переписан `endpoint.Caller` для HTTP и gRPC:
  * Предвычисляются `hasResult` и `hasError` для ускорения вызова метода контроллера.
  * Упрощена сигнатура handler'ов — теперь поддерживаются только четыре варианта возвращаемых значений: `(result, error)`, `result`, `error` и отсутствие значений.
## v1.64.5
* Добавлен close в sync логгера
## v1.64.4
* Добавлена опция для переключения лога с запросом и ответ в 1 лог (для `grpc` - `"grpc handler: log"`, для `http` - `"http handler: log"`)
* Добавлена информация об приложении (название и его идентификатор) в объединённый лог
* Добавлен метод в `AuthData` для получения названия приложения
## v1.64.3
* Обновлён пакет `kafkax`:
    * Исправлен сбор метрик кафка-клиентов (consumer, producer)
    * Добавлена проверка соединения с брокером при инициализации кафка-клиентов (consumer, producer)
## v1.64.2
* Добавлена возможность отключения stdout и записи логов в файл
## v1.64.1
* Исправлено поведение закрытия kafka консьюмера. Добавлена ещё одна проверка после закрытия консьюмера
## v1.64.0
* Миграция kafkax с kafka-go на franz-go
## v1.63.3
* Исправлено поведение закрытия kafka консьюмера
## v1.63.2
* Обновлен пакет `bgjobx/handler`:
  * Исправлена ошибка, когда NextRunAt всегда был 0s
## v1.63.1
* Обновлено readme
## v1.63.0
* Добавлен метод RescheduleByCron для получения следующего времени выполнения на основе крон выражения
## v1.62.0
* Добавлен standalone `bootstrap`
## v1.61.0
* добавлен пакет `endpoint/v2` с функциями, реализованными на дженериках
* `endpoint.DefaultWrapper` теперь возвращает `Wrapper` из пакета `endpoint/v2`
## v1.60.1
* Обновлен пакет `kafkax`:
  * Исправлена периодическая ошибка при закрытии консьюмера
  * Исправлена отправка метрик консьюмера
## v1.60.0
* Обновлен пакет `bgjobx`:
  * Добавлена обработка и логирование `requestId` 
## v1.59.1
* Выпуск тега
## v1.59.0
* Обновлен пакет `grmqx`:
    * Вынесен в `grmqx/batch_handler` пакетный обработчик сообщений RabbitMq
    * Добавлена функция создания пакетного обработчика с предустановленными инструментами логирования, сбора метрик и
      восстановления при панике
## v1.58.0
* Добавлен метод отмены регистрации из реестра Healthcheck (удаление элемента):
    * Метод необходим для правильной работы Healthcheck при регистрации элементов вне блока Assembly.New
* Обновлен пакет `stompx`:
    * `stompx.ConsumerGroup` заменен на `stompx.Client`, объединяющий консумеры и паблишеры
    * Добавлен метод проверки состояния подключений Healthcheck для `stompx.Watcher` и `stompx.Publisher`
* Вынесен в локальную конфигурацию модуля (`config.yml`) параметр `healthcheckHandlerTimeout` таймаута
  обработки запроса `/internal/health`
## v1.57.1
* Скорректирована опция WithLogObserver для правильной работы с контекстом
## v1.57.0
* Добавлена опция конструктора WithLogObserver в пакет grmqx
## v1.56.0
* обновлены зависимости
* обновлена версия Go до 1.25
* обновлены правила golangci-lint
## v1.55.1
* Обновлен пакет `bgjobx/handler`, добавлен `Mux` для мультиплексирования фоновых задач
## v1.55.0
* добавлены метрики для операций BEGIN, COMMIT, ROLLBACK
* добавлена опция для указания типа транзакции в `RunInTransaction`
## v1.54.1
* Исправлена обработка результата bgjob
## v1.54.0
* Вынесен в локальную конфигурацию модуля (`config.yml`) параметр `remoteConfigReceiverTimeout` таймаута 
на получение модулем remote-конфигурации
* Обновлены зависимости
## v1.0.0
* первая версия
