package bgorm

import "gorm.io/gorm"

func F(g *gorm.DB, out any) {
	g.Select("*").Find(out)
}
