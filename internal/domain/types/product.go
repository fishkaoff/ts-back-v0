package types

import (
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ProductsFilter struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

type Product struct {
	Id    bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Name  string        `json:"name" bson:"name"`
	Price int64         `json:"price" bson:"price"`
}

func ParsePrice(val string) int64 {
	val = strings.ReplaceAll(val, ",", ".")
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0
	}
	return int64(f * 100)
}
