package main 
// special type of package that runs as a standalone program
// all packages other than "main" are library packages, meaning
// they are imported by other packages or application codes

// main package always has a "main" func which serves as
// the entrypoint of the program

// Modules:
// a collection of packages that are released together
// go.mod at the root of a project declares Modules
// it contains:
// 1 -> The module path
// 2 -> Version of GO our porject requires
// 3 -> External package dependency our project has (Optional)

