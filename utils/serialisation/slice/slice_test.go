// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package slice

import (
	"testing"
	"time"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TestStruct0 struct {
	Number             int
	BigNumber          int64
	Float64            float64
	Uint               uint
	LongString         string
	OtherString        string
	Domain             string `faker:"domain_name"`
	Array              []string
	Bool               bool
	Latitude           float32           `faker:"lat"`
	Longitude          float32           `faker:"long"`
	RealAddress        faker.RealAddress `faker:"real_address"`
	CreditCardNumber   string            `faker:"cc_number"`
	CreditCardType     string            `faker:"cc_type"`
	Email              string            `faker:"email"`
	DomainName         string            `faker:"domain_name"`
	IPV4               string            `faker:"ipv4"`
	IPV6               string            `faker:"ipv6"`
	Password           string            `faker:"password"` //nolint:gosec //G117: Exported struct field
	Jwt                string            `faker:"jwt"`      //nolint:gosec //G117: Exported struct field
	PhoneNumber        string            `faker:"phone_number"`
	MacAddress         string            `faker:"mac_address"`
	URL                string            `faker:"url"`
	UserName           string            `faker:"username"`
	TollFreeNumber     string            `faker:"toll_free_number"`
	E164PhoneNumber    string            `faker:"e_164_phone_number"`
	TitleMale          string            `faker:"title_male"`
	TitleFemale        string            `faker:"title_female"`
	FirstName          string            `faker:"first_name"`
	FirstNameMale      string            `faker:"first_name_male"`
	FirstNameFemale    string            `faker:"first_name_female"`
	LastName           string            `faker:"last_name"`
	Name               string            `faker:"name"`
	UnixTime           int64             `faker:"unix_time"`
	Date               string            `faker:"date"`
	Time               string            `faker:"time"`
	MonthName          string            `faker:"month_name"`
	Year               string            `faker:"year"`
	DayOfWeek          string            `faker:"day_of_week"`
	DayOfMonth         string            `faker:"day_of_month"`
	Timestamp          string            `faker:"timestamp"`
	Century            string            `faker:"century"`
	TimeZone           string            `faker:"timezone"`
	TimePeriod         string            `faker:"time_period"`
	Word               string            `faker:"word"`
	Sentence           string            `faker:"sentence"`
	Paragraph          string            `faker:"paragraph"`
	Currency           string            `faker:"currency"`
	Amount             float64           `faker:"amount"`
	AmountWithCurrency string            `faker:"amount_with_currency"`
	UUIDHypenated      string            `faker:"uuid_hyphenated"`
	UUID               string            `faker:"uuid_digit"`
	PaymentMethod      string            `faker:"oneof: cc, paypal, check, money order"` // oneof will randomly pick one of the comma-separated values supplied in the tag
	AccountID          int               `faker:"oneof: 15, 27, 61"`                     // use commas to separate the values for now. Future support for other separator characters may be added
	Price32            float32           `faker:"oneof: 4.95, 9.99, 31997.97"`
	Price64            float64           `faker:"oneof: 47463.9463525, 993747.95662529, 11131997.978767990"`
	NumS64             int64             `faker:"oneof: 1, 2"`
	NumS32             int32             `faker:"oneof: -3, 4"`
	NumS16             int16             `faker:"oneof: -5, 6"`
	NumS8              int8              `faker:"oneof: 7, -8"`
	NumU64             uint64            `faker:"oneof: 9, 10"`
	NumU32             uint32            `faker:"oneof: 11, 12"`
	NumU16             uint16            `faker:"oneof: 13, 14"`
	NumU8              uint8             `faker:"oneof: 15, 16"`
	NumU               uint              `faker:"oneof: 17, 18"`
}

type TestStruct1 struct {
	Name        string
	Number      int
	BigNumber   int64
	Float64     float64
	Duration    int `mapstructure:"time_duration"`
	Uint        uint
	LongString  string
	OtherString string
	Domain      string `faker:"domain_name"`
	UUID        string
	Array       []int
	Bool        bool
	Struct      TestStruct0
}

type TestStruct2WithTime struct {
	Time     time.Time     `mapstructure:"some_time"`
	Duration time.Duration `mapstructure:"some_duration"`
}
type TestStruct3WithTime struct {
	Time     time.Time     `mapstructure:"some_time"`
	Duration time.Duration `mapstructure:"some_duration"`
	Struct   TestStruct2WithTime
}

type TestStruct4 struct {
	Duration time.Duration `mapstructure:"some_duration"`
	Test     string
	Struct   TestStruct2WithTime
}

func TestToSlice(t *testing.T) {
	t.Run("generic", func(t *testing.T) {
		testStruct := TestStruct1{}
		require.NoError(t, faker.FakeData(&testStruct))
		random, err := faker.RandomInt(0, 1000, 50)
		require.NoError(t, err)
		testStruct.Array = random
		// Empty slices have no entries in the flattened representation.
		testStruct.Struct.Array = []string{"second", "first"}

		structSlice, err := ToSlice[TestStruct1](&testStruct)
		require.NoError(t, err)
		newStruct := TestStruct1{}
		require.NoError(t, FromSlice[TestStruct1](structSlice, &newStruct))
		assert.Equal(t, testStruct, newStruct)
	})
	t.Run("with time", func(t *testing.T) {
		random, err := faker.RandomInt(0, 1000, 2)
		require.NoError(t, err)
		testStruct := TestStruct3WithTime{
			Time:     time.Now().UTC(),
			Duration: time.Duration(random[0]) * time.Minute,
			Struct: TestStruct2WithTime{
				Time:     time.Unix(faker.RandomUnixTime(), 0),
				Duration: time.Duration(random[1]) * time.Second,
			},
		}
		structSlice, err := ToSlice[TestStruct3WithTime](&testStruct)
		require.NoError(t, err)
		newStruct := TestStruct3WithTime{}
		require.NoError(t, FromSlice[TestStruct3WithTime](structSlice, &newStruct))
		assert.WithinDuration(t, testStruct.Time, newStruct.Time, 0)
		assert.Equal(t, testStruct.Duration, newStruct.Duration)
		assert.WithinDuration(t, testStruct.Struct.Time, newStruct.Struct.Time, 0)
		assert.Equal(t, testStruct.Struct.Duration, newStruct.Struct.Duration)
	})

	t.Run("args", func(t *testing.T) {
		testStruct := TestStruct4{}
		someText := faker.Paragraph()
		now := time.Now().UTC()
		require.NoError(t, FromArgs[TestStruct4](&testStruct, "some_duration", "15m", "test", someText, "struct.some_duration", "5h10m50s", "struct.some_time", now.Format(time.RFC3339Nano)))
		duration, err := time.ParseDuration("5h10m50s")
		require.NoError(t, err)
		assert.Equal(t, duration, testStruct.Struct.Duration)
		assert.Equal(t, 15*time.Minute, testStruct.Duration)
		assert.Equal(t, someText, testStruct.Test)
		assert.WithinDuration(t, now, testStruct.Struct.Time, 0)
	})

}
