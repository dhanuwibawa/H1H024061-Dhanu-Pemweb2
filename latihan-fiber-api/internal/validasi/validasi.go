package validasi

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validasi = validator.New()

// Pola NIM: diawali huruf H dan karakter kedua harus angka.
var polaNIM = regexp.MustCompile(`^H[0-9].*$`)

// Mendaftarkan aturan validasi kustom.
func init() {
	err := validasi.RegisterValidation("nim", func(fl validator.FieldLevel) bool {
		return polaNIM.MatchString(fl.Field().String())
	})

	if err != nil {
		panic(err)
	}
}

func PesanGalat(err error) map[string]string {
	galat := make(map[string]string)

	if kesalahan, ok := err.(validator.ValidationErrors); ok {
		for _, e := range kesalahan {
			galat[e.Field()] = susunPesan(e)
		}
	}

	return galat
}

func Periksa(data interface{}) map[string]string {
	err := validasi.Struct(data)

	if err != nil {
		return PesanGalat(err)
	}

	return nil
}

func susunPesan(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return e.Field() + " wajib diisi"
	case "email":
		return e.Field() + " harus berupa email yang valid"
	case "min":
		return e.Field() + " minimal " + e.Param() + " karakter"
	case "max":
		return e.Field() + " maksimal " + e.Param() + " karakter"
	case "gte":
		return e.Field() + " minimal bernilai " + e.Param()
	case "lte":
		return e.Field() + " maksimal bernilai " + e.Param()
	case "nim":
		return "NIM harus diawali huruf H dan diikuti angka"
	default:
		return strings.ToLower(e.Field()) + " tidak valid"
	}
}
