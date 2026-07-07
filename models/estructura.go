package models

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/astaxie/beego/orm"
)

type Estructura struct {
	Id                 int               `orm:"column(id);pk"`
	FechaCreacion      string            `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	FechaModificacion  string            `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	Activo             bool              `orm:"column(activo)"`
	EstructuraPadre    *Estructura       `orm:"column(estructura_padre);rel(fk);null"`
	Orden              int               `orm:"column(orden)"`
	PlantillaVersionId *PlantillaVersion `orm:"column(plantilla_version_id);rel(fk)"`
	CampoId            *Campo            `orm:"column(campo_id);rel(fk);null"`
}

func (t *Estructura) TableName() string {
	return "estructura"
}

func init() {
	orm.RegisterModel(new(Estructura))
}

func AddEstructura(m *Estructura) (id int64, err error) {
	o := orm.NewOrm()
	if err = o.Begin(); err != nil {
		return
	}
	if m.Id == 0 {
		if _, err = o.Raw("LOCK TABLE estructura IN EXCLUSIVE MODE").Exec(); err != nil {
			_ = o.Rollback()
			return
		}
		if err = o.Raw("SELECT COALESCE(MAX(id), 0) + 1 FROM estructura").QueryRow(&m.Id); err != nil {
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

func GetEstructuraById(id int) (v *Estructura, err error) {
	o := orm.NewOrm()
	v = &Estructura{}
	if err = o.QueryTable(new(Estructura)).Filter("id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllEstructura(query map[string]string, fields []string, sortby []string, order []string, offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Estructura)).RelatedSel()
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

	var l []Estructura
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

func UpdateEstructuraById(m *Estructura) (err error) {
	o := orm.NewOrm()
	v := Estructura{Id: m.Id}
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeleteEstructura(id int) (err error) {
	o := orm.NewOrm()
	v := Estructura{Id: id}
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Estructura{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
