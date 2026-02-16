package logger

import (
	"os"
	"ricebean/pkg/logger/interfaces"
	logruswrapper "ricebean/pkg/logger/logrus"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	// Log 用于系统日志（格式自由，给人看）
	Log interfaces.Logger = InitSystemLogger("./logs/app.log", zapcore.DebugLevel)
	// Event 专门用于发往 LogServer 的数据 (支持 Hook 转发)
	logData *zap.Logger = InitDataLogger(func(p []byte) {
		// 这里 p 是 []byte，直接封装进你的 PB 协议发送即可
		// 示例：
		// pbMsg := &pb.LogMessage{Data: p}
		// rpcClient.Send(pbMsg)

		// 提示：生产环境建议这里用 channel 缓冲，避免阻塞游戏主逻辑
	})
)

// 数据收集
func LogData(msg string, fields ...zap.Field) {
	logData.Info(msg, fields...)
}

// RemoteSender 定义转发接口，p 是 zap 序列化后的 JSON 二进制数据
type RemoteSender func(p []byte)

// SetLogger rewrites the default logger
func SetLogger(l interfaces.Logger) {
	if l != nil {
		Log = l
	}
}

// ---------------------------------------------------------
// 1. 初始化系统日志 (System Logger) initSystemLogger
// ---------------------------------------------------------
func InitSystemLogger(logPath string, level zapcore.Level) interfaces.Logger {
	// 1. 配置按日期旋转的 Writer
	// logPath 示例: "./logs/app.log"
	// 这里使用 .%Y%m%d 格式化后缀
	writer, err := rotatelogs.New(
		logPath+".%Y%m%d",                         // 切割后的文件名格式：app.log.20260124
		rotatelogs.WithLinkName(logPath),          // 生成一个软链接指向当前最新的日志文件 (app.log)
		rotatelogs.WithMaxAge(7*24*time.Hour),     // 日志保留 7 天
		rotatelogs.WithRotationTime(24*time.Hour), // 每 24 小时切割一次
	)
	if err != nil {
		panic("failed to initialize rotatelogs: " + err.Error())
	}

	// 2. 自定义时间格式化函数
	customTimeEncoder := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		// 完美的 2006-01-02 15:04:05.000 格式
		enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
	}

	// 3. 配置文件输出的 Encoder (给 ClickHouse 用的纯 JSON)
	fileEncoderConfig := zap.NewProductionEncoderConfig()
	fileEncoderConfig.EncodeTime = customTimeEncoder
	fileEncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder // 大写 INFO

	// 4. 配置控制台输出的 Encoder (给人看的彩色格式)
	consoleEncoderConfig := zap.NewProductionEncoderConfig()
	consoleEncoderConfig.EncodeTime = customTimeEncoder
	consoleEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // 彩色级别

	// 5. 核心配置：使用 Tee 实现双路输出
	core := zapcore.NewTee(
		// 控制台：彩色 Console 格式
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(consoleEncoderConfig),
			zapcore.AddSync(os.Stdout),
			level,
		),
		// 文件：标准 JSON 格式 (方便 ClickHouse/Vector 采集)
		zapcore.NewCore(
			zapcore.NewJSONEncoder(fileEncoderConfig),
			zapcore.AddSync(writer),
			level,
		),
	)

	// 6. 创建 Logger
	// AddCaller: 记录代码行号
	// AddCallerSkip: 如果你对这个 logger 进行了二次封装，需要跳过一层
	l := zap.New(core, zap.AddCaller()).Sugar()
	defer l.Sync() // 退出前刷入磁盘
	return l
}

// ---------------------------------------------------------
// 2. 初始化数据日志 (Data Logger / ClickHouse)
// ---------------------------------------------------------
func InitDataLogger(remoteHandler RemoteSender) *zap.Logger {
	// 数据日志通常不需要复杂的控制台显示，直接定义其 JSON 编码规则
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
	}

	// 核心：将 zap 的输出对接你的远程发送函数
	writer := zapcore.AddSync(&dataWriter{send: remoteHandler})

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		writer,
		zap.InfoLevel, // 数据采集通常固定为 Info 级别
	)

	// DataLogger 不需要 AddCaller (行号)，追求极致性能
	logData := zap.New(core).With(zap.String("node", "gs_1"))
	return logData
}

// 辅助结构：实现 zapcore.WriteSyncer 接口
type dataWriter struct {
	send RemoteSender
}

func (w *dataWriter) Write(p []byte) (n int, err error) {
	if w.send != nil {
		w.send(p) // 这里的 p 就是 JSON 二进制流
	}
	return len(p), nil
}
func (w *dataWriter) Sync() error { return nil }

func gameLogger() interfaces.Logger {
	plog := logrus.New()
	plog.Formatter = new(logrus.TextFormatter)
	plog.Level = logrus.DebugLevel

	log := plog.WithFields(logrus.Fields{
		"source": "ricebean", //pitaya
	})

	//------------------------------------
	// 配置日志切割规则：每天生成一个文件，保留 7 天
	logPath := "./logs/app.log" // 日志文件路径
	writer, _ := rotatelogs.New(
		logPath+".%Y%m%d",                         // 切割后的文件名格式（如 app.log.20240520）
		rotatelogs.WithMaxAge(7*24*time.Hour),     // 日志保留 7 天
		rotatelogs.WithRotationTime(24*time.Hour), // 每 24 小时切割一次
	)

	// 给 logger 设置日志切割 Hook
	plog.AddHook(lfshook.NewHook(
		lfshook.WriterMap{
			logrus.InfoLevel:  writer, // Info 及以上级别日志写入切割文件
			logrus.WarnLevel:  writer,
			logrus.ErrorLevel: writer,
			logrus.FatalLevel: writer,
			logrus.PanicLevel: writer,
		},
		&logrus.TextFormatter{ // 日志格式
			TimestampFormat: "2006-01-02 15:04:05.000",
		},
	))
	//------------------------------------
	return logruswrapper.NewWithFieldLogger(log)
}

/*

func gameLogger() interfaces.Logger {
	plog := logrus.New()
	plog.Formatter = new(logrus.TextFormatter)
	plog.Level = logrus.DebugLevel

	log := plog.WithFields(logrus.Fields{
		"source": "ricebean", //pitaya
	})

	//------------------------------------
	// 配置日志切割规则：每天生成一个文件，保留 7 天
	logPath := "./logs/app.log" // 日志文件路径
	writer, _ := rotatelogs.New(
		logPath+".%Y%m%d",                         // 切割后的文件名格式（如 app.log.20240520）
		rotatelogs.WithMaxAge(7*24*time.Hour),     // 日志保留 7 天
		rotatelogs.WithRotationTime(24*time.Hour), // 每 24 小时切割一次
	)

	// 给 logger 设置日志切割 Hook
	plog.AddHook(lfshook.NewHook(
		lfshook.WriterMap{
			logrus.InfoLevel:  writer, // Info 及以上级别日志写入切割文件
			logrus.WarnLevel:  writer,
			logrus.ErrorLevel: writer,
			logrus.FatalLevel: writer,
			logrus.PanicLevel: writer,
		},
		&logrus.TextFormatter{ // 日志格式
			TimestampFormat: "2006-01-02 15:04:05.000",
		},
	))
	//------------------------------------
	return logruswrapper.NewWithFieldLogger(log)
}

*/
