import XCTest
@testable import Yosina

final class MathematicalAlphanumericsTests: XCTestCase {
    func testBasicReplacements() {
        let transliterator = MathematicalAlphanumericsTransliterator()

        XCTAssertEqual(transliterator.transliterate("\u{1D400}"), "A") // MATHEMATICAL BOLD CAPITAL A
        XCTAssertEqual(transliterator.transliterate("\u{1D41A}"), "a") // MATHEMATICAL BOLD SMALL A
    }

    func testLetterlikeSymbolsFillingReservedGaps() {
        // Letterlike Symbols that stand in for reserved code points in the
        // Mathematical Alphanumeric Symbols block.
        let transliterator = MathematicalAlphanumericsTransliterator()

        XCTAssertEqual(transliterator.transliterate("\u{2102}"), "C") // DOUBLE-STRUCK CAPITAL C
        XCTAssertEqual(transliterator.transliterate("\u{2111}"), "I") // BLACK-LETTER CAPITAL I (was wrongly "L")
        XCTAssertEqual(transliterator.transliterate("\u{2112}"), "L") // SCRIPT CAPITAL L
        XCTAssertEqual(transliterator.transliterate("\u{212C}"), "B") // SCRIPT CAPITAL B
    }
}
