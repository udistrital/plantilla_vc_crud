package controllers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	"github.com/udistrital/plantilla_vc/models"
)

type PlantillaVersionController struct {
	beego.Controller
}

func (c *PlantillaVersionController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// @Title Post
// @Description create PlantillaVersion
// @Param	body		body 	models.PlantillaVersion	true		"body for PlantillaVersion content"
// @Success 201 {object} models.PlantillaVersion
// @Failure 400 body is empty
// @router / [post]
func (c *PlantillaVersionController) Post() {
	var v models.PlantillaVersion
	v.FechaCreacion = time.Now().Format("2006-01-02 15:04:05")
	v.FechaModificacion = time.Now().Format("2006-01-02 15:04:05")
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if _, err := models.AddPlantillaVersion(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"Sucess": true, "Status": "201", "Message": "Registration successful", "Type": "success", "Data": v}
		} else {
			logs.Error(err)
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service Post: The request contains an incorrect data type or an invalid parameter", "Data": nil}
		}
	} else {
		logs.Error(err)
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service Post: The request contains an incorrect data type or an invalid parameter", "Data": nil}
	}
	c.ServeJSON()
}

// @Title Get One
// @Description get PlantillaVersion by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.PlantillaVersion
// @Failure 400 :id is empty
// @router /:id [get]
func (c *PlantillaVersionController) GetOne() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	v, err := models.GetPlantillaVersionById(id)
	if err != nil {
		logs.Error(err)
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetOne: The request contains an incorrect parameter or no record exists", "Data": nil}
	} else {
		c.Data["json"] = map[string]interface{}{"Sucess": true, "Status": "200", "Message": "Request successful", "Type": "success", "Data": v}
	}
	c.ServeJSON()
}

// @Title Get All
// @Description get PlantillaVersion
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.PlantillaVersion
// @Failure 400
// @router / [get]
func (c *PlantillaVersionController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = 10
	var offset int64

	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Data["json"] = errors.New("Error: invalid query key/value pair")
				c.ServeJSON()
				return
			}
			query[kv[0]] = kv[1]
		}
	}

	l, err := models.GetAllPlantillaVersion(query, fields, sortby, order, offset, limit)
	if err != nil {
		logs.Error(err)
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetAll: The request contains an incorrect parameter or no record exists", "Data": nil}
	} else {
		c.Data["json"] = map[string]interface{}{"Sucess": true, "Status": "200", "Message": "Request successful", "Type": "success", "Data": l}
	}
	c.ServeJSON()
}

// @Title Put
// @Description update the PlantillaVersion
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.PlantillaVersion	true		"body for PlantillaVersion content"
// @Success 200 {object} models.PlantillaVersion
// @Failure 400 :id is not int
// @router /:id [put]
func (c *PlantillaVersionController) Put() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	v := models.PlantillaVersion{Id: id}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		parts := strings.Fields(strings.TrimSpace(v.FechaCreacion))
		if len(parts) >= 2 {
			v.FechaCreacion = parts[0] + " " + parts[1]
		}
		v.FechaModificacion = time.Now().Format("2006-01-02 15:04:05")
		if err := models.UpdatePlantillaVersionById(&v); err == nil {
			c.Data["json"] = map[string]interface{}{"Sucess": true, "Status": "200", "Message": "Update successful", "Type": "success", "Data": v}
		} else {
			logs.Error(err)
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service Put: The request contains an incorrect parameter or no record exists", "Data": nil}
		}
	} else {
		logs.Error(err)
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service Put: The request contains an incorrect parameter or no record exists", "Data": nil}
	}
	c.ServeJSON()
}

// @Title Delete
// @Description delete the PlantillaVersion
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 400 id is empty
// @router /:id [delete]
func (c *PlantillaVersionController) Delete() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err := models.DeletePlantillaVersion(id); err == nil {
		c.Data["json"] = map[string]interface{}{"Sucess": true, "Status": "200", "Message": "Delete successful", "Type": "success", "Data": map[string]interface{}{"Id": id}}
	} else {
		logs.Error(err)
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service Delete: The request contains an incorrect parameter or no record exists", "Data": nil}
	}
	c.ServeJSON()
}
