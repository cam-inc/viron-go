package repositories

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/cam-inc/viron-go/lib/constant"

	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/volatiletech/sqlboiler/v4/queries/qm"
)

type (
	MongoConditions struct {
		Filter      interface{}
		FindOptions *options.FindOptions
	}

	Conditions interface {
		ConvertConditionMySQL() []qm.QueryMod
		ConvertConditionMongoDB() *MongoConditions
		ConvertPager() *Pager
	}

	Entity interface {
		Bind(interface{}) error
	}

	EntitySlice []Entity

	Repository interface {
		FindOne(context.Context, string) (Entity, error)
		Find(context.Context, Conditions) (EntitySlice, error)
		Count(context.Context, Conditions) int
		CreateOne(context.Context, Entity) (Entity, error)
		UpdateByID(context.Context, string, Entity) error
		RemoveByID(context.Context, string) error
	}

	Sort struct {
		Key   string
		Order Order
	}

	Sorts []Sort

	Order int

	Pager struct {
		Limit  int
		Offset int
		Sort   Sorts
	}

	Paginate struct {
		Size int
		Page int
		Sort []string
	}
)

const (
	Asc Order = -1 + iota*2
	Desc
)

// ソートのキーは ORDER BY 句にそのまま埋め込まれるため、カラム名として使える文字だけを受け付ける
var sortKeyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func (pg *Paginate) ConvertPager() *Pager {
	p := getPager(pg.Size, pg.Page)
	p.Sort = parseSorts(pg.Sort)
	return p
}

func (p *Pager) PaginateMongo() *options.FindOptions {
	findOptions := options.Find()
	if len(p.Sort) > 0 {
		findOptions.SetSort(p.Sort.MongoDB())
	}

	findOptions.SetLimit(int64(p.Limit))
	findOptions.SetSkip(int64(p.Offset))

	return findOptions
}

func (p *Pager) PaginateMySQL() []qm.QueryMod {
	conditions := []qm.QueryMod{}
	if orderBy := p.Sort.SQL(); orderBy != nil {
		conditions = append(conditions, orderBy)
	}

	conditions = append(conditions, qm.Limit(p.Limit))
	conditions = append(conditions, qm.Offset(p.Offset))
	return conditions
}

func getPager(size int, page int) *Pager {
	if size == 0 {
		size = constant.DEFAULT_PAGER_SIZE
	}
	if page == 0 {
		page = constant.DEFAULT_PAGER_PAGE
	}

	return &Pager{
		Limit:  size,
		Offset: (page - 1) * size,
	}
}

func parseSorts(v []string) Sorts {
	sort := Sorts{}
	for _, s := range v {
		if parsed := parseSort(s); parsed.isValid() {
			sort = append(sort, parsed)
		}
	}
	return sort
}

func parseSort(v string) Sort {
	keyValue := strings.Split(v, ":")
	if len(keyValue) != 2 {
		return Sort{Key: v}
	}
	return Sort{
		Key:   keyValue[0],
		Order: parseOrder(keyValue[1]),
	}
}

func parseOrder(o string) Order {
	switch o {
	case "asc":
		return Asc
	case "desc":
		return Desc

	}
	return Asc
}

func (o Order) String() string {
	switch o {
	case Asc:
		return "asc"
	case Desc:
		return "desc"
	}
	return "asc"
}

func (s Sort) isValid() bool {
	return sortKeyPattern.MatchString(s.Key)
}

func (s Sort) SQL() string {
	return fmt.Sprintf("%s %s", s.Key, s.Order)
}

func (s Sort) MongoDB() bson.E {
	return bson.E{Key: s.Key, Value: s.Order}
}

func (ss Sorts) SQL() qm.QueryMod {
	clauses := []string{}
	for _, s := range ss {
		if s.isValid() {
			clauses = append(clauses, s.SQL())
		}
	}
	if len(clauses) == 0 {
		return nil
	}
	return qm.OrderBy(strings.Join(clauses, ", "))
}

func (ss Sorts) MongoDB() bson.D {
	d := bson.D{}
	if len(ss) > 0 {
		for _, s := range ss {
			d = append(d, s.MongoDB())
		}
	}
	return d
}
