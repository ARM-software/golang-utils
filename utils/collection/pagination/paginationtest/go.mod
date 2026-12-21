module github.com/ARM-software/golang-utils/utils/collection/pagination/paginationtest

go 1.26.0

require (
	github.com/ARM-software/golang-utils/utils/collection/pagination v1.180.0
	github.com/ARM-software/golang-utils/utils/commonerrors v1.180.0
	github.com/ARM-software/golang-utils/utils/commonerrors/errortest v1.180.0
	github.com/ARM-software/golang-utils/utils/parallelisation v1.180.0
	github.com/ARM-software/golang-utils/utils/safecast v1.180.0
	github.com/go-faker/faker/v4 v4.12.1
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/ARM-software/golang-utils/utils/collection v1.180.0 // indirect
	github.com/ARM-software/golang-utils/utils/field v1.180.0 // indirect
	github.com/ARM-software/golang-utils/utils/ptr v1.180.0 // indirect
	github.com/ARM-software/golang-utils/utils/reflection v1.180.0 // indirect
	github.com/ARM-software/golang-utils/utils/value v1.180.0 // indirect
	github.com/deckarep/golang-set/v2 v2.9.0 // indirect
	github.com/hashicorp/errwrap v1.0.0 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/petermattis/goid v0.0.0-20250813065127-a731cc31b4fe // indirect
	github.com/sasha-s/go-deadlock v0.3.9 // indirect
	go.mongodb.org/mongo-driver v1.17.7 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/ARM-software/golang-utils/utils/collection => ../..

replace github.com/ARM-software/golang-utils/utils/collection/pagination => ..

replace github.com/ARM-software/golang-utils/utils/commonerrors => ../../../commonerrors

replace github.com/ARM-software/golang-utils/utils/parallelisation => ../../../parallelisation

replace github.com/ARM-software/golang-utils/utils/safecast => ../../../safecast

replace github.com/ARM-software/golang-utils/utils/reflection => ../../../reflection

replace github.com/ARM-software/golang-utils/utils/value => ../../../value

replace github.com/ARM-software/golang-utils/utils/ptr => ../../../ptr

replace github.com/ARM-software/golang-utils/utils/field => ../../../field

replace github.com/ARM-software/golang-utils/utils/commonerrors/errortest => ../../../commonerrors/errortest

replace github.com/ARM-software/golang-utils/utils/parallelisation/mocks => ../../../parallelisation/mocks
