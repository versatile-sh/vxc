package m

import (
	_ "github.com/golang/mock/gomock" // want `import 'github.com/golang/mock/gomock' is not allowed from list 'no-mocks': write a hand fake`
	_ "github.com/golang/mocks"       // want `import 'github.com/golang/mocks' is not allowed from list 'no-mocks'`
	_ "github.com/stretchr/testify/assert"
	_ "github.com/stretchr/testify/mock" // want `list 'no-mocks'`
	_ "go.uber.org/mock/gomock"          // want `list 'no-mocks'`
	_ "log"                              // want `import 'log' is not allowed from list 'one-logger'`
)
