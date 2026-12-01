// Package shortcut 创建与删除桌面快捷方式。
//
// 为什么需要它：装完之后必须有一个"能点开的东西"。没有入口的软件，对不熟悉
// 命令行的人来说等于没装——他会去开始菜单找，找不到就认为装失败了。
package shortcut

// Result 描述一次创建/删除的结果，供命令输出。
type Result struct {
	Created []string
	Skipped []string
	Removed []string
}
