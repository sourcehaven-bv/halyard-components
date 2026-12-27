import Halyard
import HalyardUI
import SwiftUI

/// Whose face stands before a label (face@1, vocabulary 8).
struct FaceName: Equatable {
    let name: String
    let path: String
}

/// The first face@1 of a block, or nil. Without a name it is the block's label.
func decorFace(_ block: Block) -> FaceName? {
    guard let props = decorProps(block.decor, Components.FaceV1.typeName) else { return nil }
    let p = Components.FaceV1(props)
    return FaceName(name: p.name.isEmpty ? block.name ?? "" : p.name, path: p.path)
}

/// A round picture, or initials when there is none or it does not load. It is
/// hidden from VoiceOver: the label stands next to it.
struct Face: View {
    let face: FaceName?
    @ScaledMetric private var scale: CGFloat = 1
    private let size: CGFloat

    init(_ face: FaceName?, size: CGFloat = 32) {
        self.face = face
        self.size = size
    }

    var body: some View {
        if let face, !(face.name.isEmpty && face.path.isEmpty) {
            let side = size * min(scale, 1.6)
            Initials(name: face.name, agent: false, size: side * 0.38)
                .frame(width: side, height: side)
                .overlay {
                    if let path = thumbPath(face.path) {
                        ServerImage(path, maxPixelSize: Int(side * 3)) { image in
                            if let image { image.resizable().scaledToFill() }
                        }
                    }
                }
                .clipShape(Circle())
                .accessibilityHidden(true)
        }
    }
}
