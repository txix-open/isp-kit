# Package `schema`

Пакет `schema` реализует генерацию и настройку JSON схем для структур Go с поддержкой кастомных генераторов и тегов валидации.

## Types

### CustomGenerator

Функция для кастомной генерации схемы по полю структуры.

### customSchema

Внутренняя структура для управления реестром кастомных генераторов.

**Methods:**

#### `Register(name string, f CustomGenerator)`

Регистрирует кастомный генератор под именем.

#### `Remove(name string)`

Удаляет кастомный генератор по имени.

### Schema

Псевдоним для `*github.com/txix-open/jsonschema.Schema`

### Generator

Генератор схемы.

**Methods:**

#### `NewGenerator()`

Создать и инициализировать генератор с настройками:

- `FieldNameReflector` — функция получения имени и признака обязательного поля,
- `FieldReflector` — функция установки свойств поля,
- `ExpandedStruct: true`,
- `DoNotReference: true`.

#### `Generate(obj any) Schema`

Сгенерировать JSON-схему для переданной структуры.

## Constants

Встроенные булевые keyword-генераторы:

| Константа | Значение | Назначение |
|---------|---------|-----------|
| `UIExposedTag` | `uiExposed` | Имя значения тега `schemaGen` для полей, отображаемых в UI |
| `UIExposedKeyword` | `x-ui-exposed` | Ключ в `Extras` сгенерированной схемы для таких полей |
| `SensitiveTag` | `sensitive` | Имя значения тега `schemaGen` для секретных полей |
| `SensitiveKeyword` | `x-sensitive` | Ключ в `Extras` сгенерированной схемы для таких полей |

## Functions

### `func GetNameAndRequiredFlag(field reflect.StructField) (string, bool)`

- Возвращает имя поля (с учётом тега `json`) и флаг обязательности (наличие `validate:"required"`).
- Игнорирует неэкспортируемые поля.

### `func SetProperties(field reflect.StructField, s *jsonschema.Schema)`

- Извлекает из тегов поля `schema`, `default`, `validate`, `schemaGen`.
- Устанавливает свойства схемы: `Title`, `Description`, `Default`, валидационные ограничения.
- Если указан кастомный генератор (`schemaGen`), вызывает его.

### Валидация и ограничения

- Поддерживаются теги `validate` с опциями: `max`/`lte`, `min`/`gte`, `oneof`.
- Ограничения применяются к типам `string`, `integer`, `array`.
- Примеры:
  - `max=10` ограничение максимальной длины/значения,
  - `oneof='val1' 'val2'` — перечисление допустимых значений.

### `func GetFieldName(field reflect.StructField) (string, bool)`

- Имя поля по тегу `json`, либо имя поля в camelCase, если явного имени нет.
- Возвращает `false`, если поле исключено из сериализации (`json:"-"`).

### Встроенные keyword-генераторы

Пакет регистрирует два встроенных генератора, подключаемых тегом `schemaGen`:

- `schemaGen:"uiExposed"` — добавляет в `Extras` схемы поля ключ `x-ui-exposed: true`;
- `schemaGen:"sensitive"` — добавляет ключ `x-sensitive: true`.

### `func UIExposedPaths(data []byte) ([]string, error)`

Читает JSON сгенерированной схемы и возвращает отсортированный список канонических путей полей, размеченных тегом `uiExposed`.

### `func SensitivePaths(data []byte) ([]string, error)`

То же, но для тегов `sensitive`.

### `func CanonicalPath(segments []string) string`

Склеивает сегменты пути в каноническую строку с префиксом `$.`: `["a", "b"]` → `$.a.b`.

### `func ArraySegments(path []string) []string`

Добавляет сегмент массива: последний сегмент дополняется суффиксом `[]` (`["clients"]` → `["clients[]"]`). Результующие пути совместимы с путями строчных листьев конфигурации из пакета `rc` (`VariableRefReport`).

## Usage

### Default usage flow

```go
type MyConfig struct {
    Name string `json:"name" validate:"required,min=3" schema:"Имя,Описание поля"`
    Age  int    `json:"age" validate:"min=18,max=100" default:"18"`
}

gen := schema.NewGenerator()
jsonSchema := gen.Generate(MyConfig{})
// jsonSchema теперь содержит JSON-схему с ограничениями и описаниями
```

### uiExposed / sensitive tags

```go
type OauthClient struct {
	ClientId string `json:"clientId" schemaGen:"uiExposed" schema:"ID клиента"`
	Secret   string `json:"secret" schemaGen:"sensitive"`
}

type Oauth struct {
	Clients []OauthClient `json:"clients"`
}

type MyConfig struct {
	Oauth *Oauth `json:"oauth"`
}

gen := schema.NewGenerator()
schemaJSON, _ := json.Marshal(gen.Generate(&MyConfig{}))

paths, _ := schema.UIExposedPaths(schemaJSON)
// ["$.oauth.clients[].clientId"]

sensitive, _ := schema.SensitivePaths(schemaJSON)
// ["$.oauth.clients[].secret"]
```

Полю-массиву, размеченному тегом (например, `[]string`), соответствует путь самого массива: `$.tags[]`.
