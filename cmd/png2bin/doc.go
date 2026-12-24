// Command png2bin turns a PNG file into Go source: the picture's size as
// constants and its pixels as an RGB565 slice, ready to compile into firmware
// as an icon. It writes the source, in a package named icons, to standard
// output. For logo.png the constants are LogoWidth and LogoHeight and the slice
// is LogoPng (the file's stem and extension, each capitalised).
package main
