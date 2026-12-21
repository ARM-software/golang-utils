module github.com/ARM-software/golang-utils/utils/fetch

go 1.26.0

require (
	github.com/ARM-software/golang-utils/utils/commonerrors v1.180.0
	github.com/ARM-software/golang-utils/utils/reflection v1.180.0
	github.com/ARM-software/golang-utils/utils/safecast v1.180.0
	github.com/ARM-software/golang-utils/utils/safeio v1.180.0
	github.com/ARM-software/golang-utils/utils/units/size v1.180.0
	go.uber.org/mock v0.6.0
)

require (
	github.com/ARM-software/golang-utils/utils/units/multiplication v1.180.0 // indirect
	github.com/dmarkham/enumer v1.7.2 // indirect
	github.com/pascaldekloe/name v1.0.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)

tool (
	github.com/dmarkham/enumer
	go.uber.org/mock/mockgen
)

require (
	github.com/ARM-software/golang-utils/utils/collection v1.180.0
	github.com/ARM-software/golang-utils/utils/commonerrors/errortest v1.180.0
	github.com/ARM-software/golang-utils/utils/field v1.180.0 // indirect
	github.com/ARM-software/golang-utils/utils/parallelisation v1.180.0
	github.com/ARM-software/golang-utils/utils/ptr v1.180.0 // indirect
	github.com/ARM-software/golang-utils/utils/value v1.180.0 // indirect
	github.com/deckarep/golang-set/v2 v2.9.0 // indirect
	github.com/dolmen-go/contextio v1.0.0 // indirect
	github.com/hashicorp/errwrap v1.0.0 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/petermattis/goid v0.0.0-20250813065127-a731cc31b4fe // indirect
	github.com/sasha-s/go-deadlock v0.3.9 // indirect
	github.com/stretchr/testify v1.12.1
	go.mongodb.org/mongo-driver v1.17.7 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

replace github.com/ARM-software/golang-utils/utils/reflection => ../reflection

replace github.com/ARM-software/golang-utils/utils/commonerrors => ../commonerrors

replace github.com/ARM-software/golang-utils/utils/commonerrors/errortest => ../commonerrors/errortest

replace github.com/ARM-software/golang-utils/utils/field => ../field

replace github.com/ARM-software/golang-utils/utils/ptr => ../ptr

replace github.com/ARM-software/golang-utils/utils/value => ../value

replace github.com/ARM-software/golang-utils/utils/safeio => ../safeio

replace github.com/ARM-software/golang-utils/utils/safecast => ../safecast

replace github.com/ARM-software/golang-utils/utils/units/size => ../units/size

replace github.com/ARM-software/golang-utils/utils/units/multiplication => ../units/multiplication

replace github.com/ARM-software/golang-utils/utils/parallelisation => ../parallelisation

replace github.com/ARM-software/golang-utils/utils/collection => ../collection
