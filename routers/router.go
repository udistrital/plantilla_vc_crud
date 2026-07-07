// @APIVersion 1.0.0
// @Title plantilla_vc API
// @Description CRUD para gestión de plantillas, versiones, estructura y campos
package routers

import (
	"github.com/astaxie/beego"
	"github.com/udistrital/plantilla_vc/controllers"
)

func init() {
	ns := beego.NewNamespace("/v1",
		beego.NSNamespace("/plantilla",
			beego.NSInclude(
				&controllers.PlantillaController{},
			),
		),
		beego.NSNamespace("/campo",
			beego.NSInclude(
				&controllers.CampoController{},
			),
		),
		beego.NSNamespace("/plantilla_version",
			beego.NSInclude(
				&controllers.PlantillaVersionController{},
			),
		),
		beego.NSNamespace("/estructura",
			beego.NSInclude(
				&controllers.EstructuraController{},
			),
		),
	)
	beego.AddNamespace(ns)
}
