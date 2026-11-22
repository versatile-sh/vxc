package m

import (
	_ "foo/log" // not the standard log
	_ "github.com/golang/mock/gomock"
	_ "github.com/rs/zerolog/log" // want `import 'github.com/rs/zerolog/log' is not allowed from list 'one-logger'`
	"github.com/sirupsen/logrus"  // want `import 'github.com/sirupsen/logrus' is not allowed from list 'one-logger'`
	_ "go.uber.org/zap"           // want `import 'go.uber.org/zap' is not allowed from list 'one-logger': use log/slog`
	_ "go.uber.org/zap/zapcore"   // want `import 'go.uber.org/zap/zapcore' is not allowed from list 'one-logger': use log/slog`
	. "log"                       // want `import 'log' is not allowed from list 'one-logger'`
	_ "log"                       // want `import 'log' is not allowed from list 'one-logger': use log/slog`
	l "log"                       // want `import 'log' is not allowed from list 'one-logger'`
	_ "log/slog"
	_ "mylog"
)
