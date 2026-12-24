// Command png2bin turns a PNG file into Go source: the picture's size as
// constants and its pixels as an RGB565 slice, ready to compile into firmware
// as an icon. It writes the source to standard output, in a package named icons
// or the one the -pkg option names: png2bin [-pkg NAME] FILE. For logo.png the
// constants are LogoWidth and LogoHeight and the slice is LogoPng (the file's
// stem capitalised, then Png, whatever case the extension is written in).
package main
