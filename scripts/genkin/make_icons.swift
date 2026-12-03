import Foundation
import CoreGraphics
import CoreText
import ImageIO
import UniformTypeIdentifiers

// Genkin icons: a shu-red mon coin with a see-through square hole outlined in sumi ink.
// Drawn in a 96x96 design space, the same as the mockup SVG.

let shu = CGColor(red: 0xB3/255.0, green: 0x32/255.0, blue: 0x2A/255.0, alpha: 1)
let washi = CGColor(red: 0xF7/255.0, green: 0xF4/255.0, blue: 0xEE/255.0, alpha: 1)
let sumi = CGColor(red: 0x1C/255.0, green: 0x1B/255.0, blue: 0x19/255.0, alpha: 1)

func drawLogo(_ ctx: CGContext, x: CGFloat, y: CGFloat, size: CGFloat, ringWidth: CGFloat = 3, holeStroke: CGFloat = 5) {
    let s = size / 96.0
    ctx.saveGState()
    ctx.translateBy(x: x, y: y)
    ctx.scaleBy(x: s, y: s)

    // coin with a real hole (even-odd fill)
    let coin = CGMutablePath()
    coin.addEllipse(in: CGRect(x: 4, y: 4, width: 88, height: 88))
    coin.addRect(CGRect(x: 35, y: 35, width: 26, height: 26))
    ctx.addPath(coin)
    ctx.setFillColor(shu)
    ctx.fillPath(using: .evenOdd)

    // thin washi ring
    ctx.setStrokeColor(washi)
    ctx.setLineWidth(ringWidth)
    ctx.strokeEllipse(in: CGRect(x: 13, y: 13, width: 70, height: 70))

    // sumi ink outline around the hole
    ctx.setStrokeColor(sumi)
    ctx.setLineWidth(holeStroke)
    ctx.setLineJoin(.miter)
    ctx.stroke(CGRect(x: 35, y: 35, width: 26, height: 26))
    ctx.restoreGState()
}

func makeContext(_ w: Int, _ h: Int) -> CGContext {
    let cs = CGColorSpace(name: CGColorSpace.sRGB)!
    let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0, space: cs,
                        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
    ctx.setShouldAntialias(true)
    ctx.interpolationQuality = .high
    return ctx
}

func save(_ ctx: CGContext, _ path: String) {
    let image = ctx.makeImage()!
    let url = URL(fileURLWithPath: path) as CFURL
    let dest = CGImageDestinationCreateWithURL(url, UTType.png.identifier as CFString, 1, nil)!
    CGImageDestinationAddImage(dest, image, nil)
    CGImageDestinationFinalize(dest)
}

func transparentIcon(_ size: Int, _ path: String) {
    let ctx = makeContext(size, size)
    // small icons get a slightly bolder ring and outline so they stay visible
    let small = size <= 48
    drawLogo(ctx, x: 0, y: 0, size: CGFloat(size), ringWidth: small ? 4 : 3, holeStroke: small ? 6 : 5)
    save(ctx, path)
}

func touchIcon(_ size: Int, _ path: String) {
    // iOS shows transparent corners as black, so the home-screen icon sits on washi paper
    let ctx = makeContext(size, size)
    ctx.setFillColor(washi)
    ctx.fill(CGRect(x: 0, y: 0, width: size, height: size))
    let logo = CGFloat(size) * 0.8
    drawLogo(ctx, x: (CGFloat(size) - logo) / 2, y: (CGFloat(size) - logo) / 2, size: logo)
    save(ctx, path)
}

func splash(_ w: Int, _ h: Int, _ path: String) {
    let ctx = makeContext(w, h)
    ctx.setFillColor(washi)
    ctx.fill(CGRect(x: 0, y: 0, width: w, height: h))
    let shortSide = CGFloat(min(w, h))
    let logo = shortSide * 0.26
    drawLogo(ctx, x: (CGFloat(w) - logo) / 2, y: (CGFloat(h) - logo) / 2, size: logo)

    // "Genkin" near the bottom, as on the original launch screens
    let fontSize = shortSide * 0.045
    let font = CTFontCreateWithName("HiraMinProN-W6" as CFString, fontSize, nil)
    let attrs: [NSAttributedString.Key: Any] = [
        NSAttributedString.Key(kCTFontAttributeName as String): font,
        NSAttributedString.Key(kCTForegroundColorAttributeName as String): sumi
    ]
    let line = CTLineCreateWithAttributedString(NSAttributedString(string: "Genkin", attributes: attrs))
    let bounds = CTLineGetBoundsWithOptions(line, .useGlyphPathBounds)
    let baseline = CGFloat(h) * 0.085
    ctx.textPosition = CGPoint(x: (CGFloat(w) - bounds.width) / 2 - bounds.minX, y: baseline)
    CTLineDraw(line, ctx)
    save(ctx, path)
}

let args = CommandLine.arguments
switch args[1] {
case "icon": transparentIcon(Int(args[2])!, args[3])
case "touch": touchIcon(Int(args[2])!, args[3])
case "splash": splash(Int(args[2])!, Int(args[3])!, args[4])
default: print("unknown")
}
