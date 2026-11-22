package middleware

import (
	"errors"
	"net/http"
	"passkey-server/utils/apierror"
	"passkey-server/utils/logger"

	"github.com/jackc/pgx/v5/pgconn"
)

func ErrorHandler(h func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err != nil {
			switch err := err.(type) {
			case *apierror.ApiError:
				err.Send(w)
				logger.Errorf("[ErrorMiddleware] ApiError thrown: %v", *err)
			default:
				logger.Errorf("[ErrorMiddleware] Unexpected error on %s %s: %s", r.Method, r.URL.Path, err.Error())
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) {
					logger.Errorf("[ErrorMiddleware] Postgres error: code=%s message=%q detail=%q hint=%q position=%d table=%q column=%q constraint=%q",
						pgErr.Code, pgErr.Message, pgErr.Detail, pgErr.Hint, pgErr.Position, pgErr.TableName, pgErr.ColumnName, pgErr.ConstraintName)
				}
				apierror.NewApiError(
					http.StatusInternalServerError,
					"UNEXPECTED_ERROR",
					"Please wait and try again",
					"An unexpected internal error has occurred").Send(w)
			}
		}
	}
}
