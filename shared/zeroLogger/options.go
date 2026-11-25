package zerologger

const (
	defaultEnvProd    = "prod"            // Указывает окружение для продакшена
	defaultEnvLocal   = "local"           // Указывает окружение для локальной разработки
	defaultLevelInfo  = "INFO"            // Указывает уровень логирования для информации
	defaultLevelDebug = "DEBUG"           // Указывает уровень логирования для отладки
	defaultLevelError = "ERROR"           // Указывает уровень логирования для ошибок
	defaultFilePath   = "log/default.log" // Указывает путь к файлу логов по умолчанию
	defaultMaxSize    = 32                // Указывает максимальный размер лог файла в мегабайтах
	defaultMaxBackups = 10                // Указывает максимальное количество старых лог файлов, которые будут храниться
	defaultMaxAge     = 30                // days
)

// LoggerOption содержит параметры настройки логирования.
type LoggerOption struct {
	env      string // Указывает окружение, в котором работает приложение (например, "prod" или "local").
	level    string // Указывает уровень логирования (например, "INFO", "DEBUG", "ERROR").
	filePath string // Указывает путь к файлу логов, если окружение "prod".

	maxSize    int // Указывает максимальный размер лог файла в мегабайтах, после которого он будет ротирован.
	maxBackups int // Указывает максимальное количество старых лог файлов, которые будут храниться.
	maxAge     int // Указывает максимальное количество дней жизни лог файлов.
}

// NewLoggerOption создаёт экземпляр LoggerOption с дефолтными значениями.
func NewLoggerOption() *LoggerOption {
	return &LoggerOption{
		env:        defaultEnvLocal,
		level:      defaultLevelInfo,
		filePath:   defaultFilePath,
		maxSize:    defaultMaxSize,
		maxBackups: defaultMaxBackups,
		maxAge:     defaultMaxAge,
	}
}

// Option - функция для настройки параметров логирования.
type Option func(*LoggerOption)

// Env устанавливает окружение для логирования.
func Env(env string) Option {
	return func(lo *LoggerOption) {
		lo.env = env
	}
}

// Level устанавливает уровень логирования.
func Level(level string) Option {
	return func(lo *LoggerOption) {
		lo.level = level
	}
}

// FilePath устанавливает путь к файлу логов.
func FilePath(path string) Option {
	return func(lo *LoggerOption) {
		lo.filePath = path
	}
}

// MaxSize устанавливает максимальный размер лог файла в мегабайтах, после которого он будет ротирован.
func MaxSize(size int) Option {
	return func(lo *LoggerOption) {
		lo.maxSize = size
	}
}

// MaxBackups устанавливает максимальное количество старых лог файлов.
func MaxBackups(count int) Option {
	return func(lo *LoggerOption) {
		lo.maxBackups = count
	}
}

// MaxAge устанавливает максимальное количество дней жизни лог файлов.
func MaxAge(days int) Option {
	return func(lo *LoggerOption) {
		lo.maxAge = days
	}
}
