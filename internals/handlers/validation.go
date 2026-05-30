package handlers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

func bindErrorMessage(err error) map[string]string {
	var verrs validator.ValidationErrors

	if !errors.As(err, &verrs) {
		return map[string]string{
			"error": err.Error(),
		}
	}

	for _, fe := range verrs {
		field := strings.ToLower(fe.Field())

		switch fe.Tag() {
		case "oneof":
			if field == "role" {
				return map[string]string{
					"role": "role must be onf of: user, admin, moderator.",
				}
			}
			return map[string]string{
				"role":fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(fe.Param(), " ", ", ")),
			}
		case "required":
			return map[string]string{
				field: fmt.Sprintf("%s is required", field),
			}
		case "email":
			return map[string]string{"email": "email must be a valid email address"}
		}
	}

	return map[string]string{
		"_": verrs[0].Error(),
	}
}
