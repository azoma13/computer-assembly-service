package zeroLogger

type Option func(*LoggerOption)

func Env(env string) Option {
	return func(lo *LoggerOption) {
		lo.env = env
	}
}

func Level(level string) Option {
	return func(lo *LoggerOption) {
		lo.level = level
	}
}

func FilePath(path string) Option {
	return func(lo *LoggerOption) {
		lo.filePath = path
	}
}

func MaxSize(size int) Option {
	return func(lo *LoggerOption) {
		lo.maxSize = size
	}
}

func MaxBackups(count int) Option {
	return func(lo *LoggerOption) {
		lo.maxBackups = count
	}
}

func MaxAge(days int) Option {
	return func(lo *LoggerOption) {
		lo.maxAge = days
	}
}
