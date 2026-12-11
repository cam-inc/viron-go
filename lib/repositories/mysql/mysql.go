package mysql

import (
	"strings"

	"github.com/cam-inc/viron-go/lib/repositories"

	"github.com/volatiletech/sqlboiler/v4/queries/qm"
)

func GetOrderBy(sort []string) qm.QueryMod {
	if len(sort) > 0 {
		orderBy := strings.Join(sort, ",")
		return qm.OrderBy(orderBy)
	}
	return nil
}

func GenOrderBy(sort []repositories.Sort) qm.QueryMod {
	return repositories.Sorts(sort).SQL()
}
