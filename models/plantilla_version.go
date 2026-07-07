package models

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/astaxie/beego/orm"
)

type PlantillaVersion struct {
	Id                int        `orm:"column(id);pk"`
	FechaCreacion     string     `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	FechaModificacion string     `orm:"column(fecha_modificacion);type(timestamp without time zone)"`
	Activo            bool       `orm:"column(activo)"`
	Version           int        `orm:"column(version)"`
	Estado            int        `orm:"column(estado)"`
	PlantillaId       *Plantilla `orm:"column(plantilla_id);rel(fk)"`
}

func (t *PlantillaVersion) TableName() string {
	return "plantilla_version"
}

func (t *PlantillaVersion) TableUnique() [][]string {
	return [][]string{
		{"PlantillaId", "Version"},
	}
}

func init() {
	orm.RegisterModel(new(PlantillaVersion))
}

func AddPlantillaVersion(m *PlantillaVersion) (id int64, err error) {
	o := orm.NewOrm()
	if err = o.Begin(); err != nil {
		return
	}
	if m.Id == 0 {
		if _, err = o.Raw("LOCK TABLE plantilla_version IN EXCLUSIVE MODE").Exec(); err != nil {
			_ = o.Rollback()
			return
		}
		if err = o.Raw("SELECT COALESCE(MAX(id), 0) + 1 FROM plantilla_version").QueryRow(&m.Id); err != nil {
			_ = o.Rollback()
			return
		}
	}
	if id, err = o.Insert(m); err != nil {
		_ = o.Rollback()
		return
	}
	err = o.Commit()
	return
}

func GetPlantillaVersionById(id int) (v *PlantillaVersion, err error) {
	o := orm.NewOrm()
	v = &PlantillaVersion{}
	if err = o.QueryTable(new(PlantillaVersion)).Filter("id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllPlantillaVersion(query map[string]string, fields []string, sortby []string, order []string, offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(PlantillaVersion)).RelatedSel()
	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	var sortFields []string
	if len(sortby) != 0 {
		if len(sortby) == len(order) {
			for i, v := range sortby {
				orderby := ""
				if order[i] == "desc" {
					orderby = "-" + v
				} else if order[i] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
			qs = qs.OrderBy(sortFields...)
		} else if len(sortby) != len(order) && len(order) == 1 {
			for _, v := range sortby {
				orderby := ""
				if order[0] == "desc" {
					orderby = "-" + v
				} else if order[0] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
		} else if len(sortby) != len(order) && len(order) != 1 {
			return nil, errors.New("Error: 'sortby', 'order' sizes mismatch or 'order' size is not 1")
		}
	} else {
		if len(order) != 0 {
			return nil, errors.New("Error: unused 'order' fields")
		}
	}

	var l []PlantillaVersion
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, nil
	}
	return nil, err
}

func UpdatePlantillaVersionById(m *PlantillaVersion) (err error) {
	o := orm.NewOrm()
	v := PlantillaVersion{Id: m.Id}
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeletePlantillaVersion(id int) (err error) {
	o := orm.NewOrm()
	v := PlantillaVersion{Id: id}
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&PlantillaVersion{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
