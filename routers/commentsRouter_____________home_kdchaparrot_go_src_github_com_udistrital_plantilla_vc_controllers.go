package routers

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context/param"
)

func init() {

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:CampoController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:EstructuraController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"] = append(beego.GlobalControllerRouter["github.com/udistrital/plantilla_vc/controllers:PlantillaVersionController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

}
