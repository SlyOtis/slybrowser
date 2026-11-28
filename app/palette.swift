import AppKit

struct Row: Codable {
    let id: String
    let title: String
    var subtitle: String?
    var badge: String?
    var symbol: String?
    var tint: String?
    var section: String?
}

struct Action: Codable {
    let id: String
    let label: String
    let key: String
}

struct Typed: Codable {
    let id: String
    let title: String
    var subtitle: String?
    var symbol: String?
    var tint: String?
}

struct Spec: Codable {
    let title: String
    var placeholder: String?
    var icon: String?
    var query: String?
    var rows: [Row]
    var actions: [Action]?
    var typed: Typed?
}

struct Chosen: Codable {
    let id: String
    let action: String
    let query: String
}

enum Item {
    case header(String)
    case row(Row, Int)
}

let tints: [String: NSColor] = [
    "blue": .systemBlue, "purple": .systemPurple, "pink": .systemPink, "orange": .systemOrange,
    "green": .systemGreen, "teal": .systemTeal, "yellow": .systemYellow, "red": .systemRed,
    "indigo": .systemIndigo, "gray": .systemGray,
]

let keyNames: [String: String] = [
    "return": "↵", "cmd+return": "⌘↵", "opt+return": "⌥↵", "shift+return": "⇧↵", "cmd+delete": "⌘⌫",
]

func label(_ text: String, size: CGFloat, weight: NSFont.Weight, color: NSColor) -> NSTextField {
    let field = NSTextField(labelWithString: text)
    field.font = .systemFont(ofSize: size, weight: weight)
    field.textColor = color
    field.lineBreakMode = .byTruncatingTail
    field.translatesAutoresizingMaskIntoConstraints = false
    field.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
    return field
}

final class Capsule: NSView {
    init(text: String, mono: Bool) {
        super.init(frame: .zero)
        translatesAutoresizingMaskIntoConstraints = false
        wantsLayer = true
        layer?.cornerRadius = 5
        layer?.backgroundColor = NSColor.labelColor.withAlphaComponent(0.08).cgColor
        let field = label(text, size: 11, weight: .medium, color: .secondaryLabelColor)
        if mono {
            field.font = .monospacedSystemFont(ofSize: 11, weight: .medium)
        }
        field.setContentCompressionResistancePriority(.required, for: .horizontal)
        addSubview(field)
        NSLayoutConstraint.activate([
            field.leadingAnchor.constraint(equalTo: leadingAnchor, constant: 6),
            field.trailingAnchor.constraint(equalTo: trailingAnchor, constant: -6),
            field.topAnchor.constraint(equalTo: topAnchor, constant: 2),
            field.bottomAnchor.constraint(equalTo: bottomAnchor, constant: -2),
        ])
        setContentCompressionResistancePriority(.required, for: .horizontal)
        setContentHuggingPriority(.required, for: .horizontal)
    }

    required init?(coder: NSCoder) { nil }
}

final class SelectedRow: NSTableRowView {
    override func drawSelection(in dirtyRect: NSRect) {
        NSColor.controlAccentColor.withAlphaComponent(0.28).setFill()
        NSBezierPath(roundedRect: bounds.insetBy(dx: 8, dy: 1), xRadius: 9, yRadius: 9).fill()
    }

    override var isEmphasized: Bool {
        get { true }
        set {}
    }
}

final class KeyPanel: NSPanel {
    override var canBecomeKey: Bool { true }
}

final class Palette: NSObject, NSApplicationDelegate, NSTableViewDataSource, NSTableViewDelegate, NSTextFieldDelegate, NSWindowDelegate {
    let spec: Spec
    let actions: [Action]
    var items: [Item] = []
    var panel: KeyPanel!
    let search = NSTextField()
    let table = NSTableView()
    let count = NSTextField(labelWithString: "")
    var finished = false
    var opened = Date()

    init(spec: Spec) {
        self.spec = spec
        self.actions = spec.actions?.isEmpty == false ? spec.actions! : [Action(id: "open", label: "Open", key: "return")]
    }

    func applicationDidFinishLaunching(_ notification: Notification) {
        let screen = NSScreen.screens.first { NSMouseInRect(NSEvent.mouseLocation, $0.frame, false) } ?? NSScreen.main!
        let size = NSSize(width: min(720, screen.visibleFrame.width * 0.6), height: min(520, screen.visibleFrame.height * 0.6))
        let origin = NSPoint(x: screen.visibleFrame.midX - size.width / 2, y: screen.visibleFrame.maxY - screen.visibleFrame.height * 0.16 - size.height)
        panel = KeyPanel(contentRect: NSRect(origin: origin, size: size), styleMask: [.borderless, .fullSizeContentView, .nonactivatingPanel], backing: .buffered, defer: false)
        panel.level = .floating
        panel.becomesKeyOnlyIfNeeded = false
        panel.hidesOnDeactivate = false
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.hasShadow = true
        panel.isMovableByWindowBackground = true
        panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary]
        panel.delegate = self

        let glass = NSVisualEffectView()
        glass.material = .hudWindow
        glass.blendingMode = .behindWindow
        glass.state = .active
        glass.wantsLayer = true
        glass.layer?.cornerRadius = 16
        glass.layer?.masksToBounds = true
        glass.layer?.borderWidth = 1
        glass.layer?.borderColor = NSColor.white.withAlphaComponent(0.12).cgColor
        panel.contentView = glass

        let logo = NSImageView()
        logo.translatesAutoresizingMaskIntoConstraints = false
        logo.imageScaling = .scaleProportionallyUpOrDown
        if let path = spec.icon, let image = NSImage(contentsOfFile: path) {
            logo.image = image
        }

        search.translatesAutoresizingMaskIntoConstraints = false
        search.isBordered = false
        search.drawsBackground = false
        search.focusRingType = .none
        search.font = .systemFont(ofSize: 22, weight: .regular)
        search.placeholderString = spec.placeholder ?? "Search"
        search.stringValue = spec.query ?? ""
        search.delegate = self
        search.cell?.usesSingleLineMode = true
        search.cell?.isScrollable = true

        let title = Capsule(text: spec.title, mono: false)

        let rule = NSBox()
        rule.boxType = .separator
        rule.translatesAutoresizingMaskIntoConstraints = false
        let footRule = NSBox()
        footRule.boxType = .separator
        footRule.translatesAutoresizingMaskIntoConstraints = false

        let column = NSTableColumn(identifier: NSUserInterfaceItemIdentifier("row"))
        column.resizingMask = .autoresizingMask
        table.addTableColumn(column)
        table.headerView = nil
        table.backgroundColor = .clear
        table.style = .plain
        table.intercellSpacing = NSSize(width: 0, height: 0)
        table.selectionHighlightStyle = .regular
        table.dataSource = self
        table.delegate = self
        table.target = self
        table.action = #selector(clicked)
        table.refusesFirstResponder = true

        let scroll = NSScrollView()
        scroll.translatesAutoresizingMaskIntoConstraints = false
        scroll.drawsBackground = false
        scroll.hasVerticalScroller = true
        scroll.scrollerStyle = .overlay
        scroll.documentView = table
        scroll.contentInsets = NSEdgeInsets(top: 6, left: 0, bottom: 6, right: 0)

        let brand = label("Slyb", size: 12, weight: .semibold, color: .secondaryLabelColor)
        count.font = .systemFont(ofSize: 12)
        count.textColor = .tertiaryLabelColor
        count.translatesAutoresizingMaskIntoConstraints = false

        let hints = NSStackView()
        hints.translatesAutoresizingMaskIntoConstraints = false
        hints.orientation = .horizontal
        hints.spacing = 14
        var shown = actions.map { ($0.label, keyNames[$0.key] ?? $0.key) }
        shown.append(("Pick", "⌘1–9"))
        shown.append(("Move", "↑↓"))
        shown.append(("Close", "esc"))
        for (text, key) in shown {
            let pair = NSStackView(views: [label(text, size: 12, weight: .regular, color: .secondaryLabelColor), Capsule(text: key, mono: true)])
            pair.spacing = 5
            hints.addArrangedSubview(pair)
        }

        for view in [logo, search, title, rule, scroll, footRule, brand, count, hints] {
            glass.addSubview(view)
        }
        NSLayoutConstraint.activate([
            logo.leadingAnchor.constraint(equalTo: glass.leadingAnchor, constant: 18),
            logo.centerYAnchor.constraint(equalTo: search.centerYAnchor),
            logo.widthAnchor.constraint(equalToConstant: 34),
            logo.heightAnchor.constraint(equalToConstant: 34),
            search.leadingAnchor.constraint(equalTo: logo.trailingAnchor, constant: 12),
            search.topAnchor.constraint(equalTo: glass.topAnchor, constant: 18),
            search.trailingAnchor.constraint(equalTo: title.leadingAnchor, constant: -12),
            title.trailingAnchor.constraint(equalTo: glass.trailingAnchor, constant: -18),
            title.centerYAnchor.constraint(equalTo: search.centerYAnchor),
            rule.topAnchor.constraint(equalTo: search.bottomAnchor, constant: 16),
            rule.leadingAnchor.constraint(equalTo: glass.leadingAnchor),
            rule.trailingAnchor.constraint(equalTo: glass.trailingAnchor),
            scroll.topAnchor.constraint(equalTo: rule.bottomAnchor),
            scroll.leadingAnchor.constraint(equalTo: glass.leadingAnchor),
            scroll.trailingAnchor.constraint(equalTo: glass.trailingAnchor),
            scroll.bottomAnchor.constraint(equalTo: footRule.topAnchor),
            footRule.leadingAnchor.constraint(equalTo: glass.leadingAnchor),
            footRule.trailingAnchor.constraint(equalTo: glass.trailingAnchor),
            footRule.bottomAnchor.constraint(equalTo: glass.bottomAnchor, constant: -38),
            brand.leadingAnchor.constraint(equalTo: glass.leadingAnchor, constant: 18),
            brand.centerYAnchor.constraint(equalTo: glass.bottomAnchor, constant: -19),
            count.leadingAnchor.constraint(equalTo: brand.trailingAnchor, constant: 10),
            count.centerYAnchor.constraint(equalTo: brand.centerYAnchor),
            hints.trailingAnchor.constraint(equalTo: glass.trailingAnchor, constant: -18),
            hints.centerYAnchor.constraint(equalTo: brand.centerYAnchor),
        ])

        NSEvent.addLocalMonitorForEvents(matching: .keyDown) { [weak self] event in
            self?.pressed(event) == true ? nil : event
        }

        refresh()
        if let script = ProcessInfo.processInfo.environment["SLYB_PALETTE_SCRIPT"] {
            play(script)
        }
        NSApp.activate(ignoringOtherApps: true)
        panel.makeKeyAndOrderFront(nil)
        opened = Date()
        panel.makeFirstResponder(search)
        search.currentEditor()?.selectedRange = NSRange(location: search.stringValue.count, length: 0)
    }

    func play(_ script: String) {
        for step in script.split(separator: ",").map(String.init) {
            if step.hasPrefix("type:") {
                search.stringValue += step.dropFirst(5)
                refresh()
                continue
            }
            var code: UInt16 = 0
            var flags: NSEvent.ModifierFlags = []
            var text = ""
            switch step {
            case "down": code = 125
            case "up": code = 126
            case "esc": code = 53
            case "return": code = 36
            case "cmd+return": (code, flags) = (36, .command)
            case "opt+return": (code, flags) = (36, .option)
            case "shift+return": (code, flags) = (36, .shift)
            case "cmd+delete": (code, flags) = (51, .command)
            default:
                if step.hasPrefix("cmd+") {
                    (code, flags, text) = (18, .command, String(step.dropFirst(4)))
                }
            }
            if let event = NSEvent.keyEvent(with: .keyDown, location: .zero, modifierFlags: flags, timestamp: 0, windowNumber: 0, context: nil, characters: text, charactersIgnoringModifiers: text, isARepeat: false, keyCode: code) {
                _ = pressed(event)
            }
        }
        exit(3)
    }

    func refresh() {
        let query = search.stringValue.trimmingCharacters(in: .whitespaces)
        let words = query.lowercased().split(separator: " ").map(String.init)
        var ranked: [(Row, Int, Int)] = []
        for (index, row) in spec.rows.enumerated() {
            let name = row.title.lowercased()
            let rest = [row.subtitle ?? "", row.badge ?? "", row.section ?? ""].joined(separator: " ").lowercased()
            if words.isEmpty {
                ranked.append((row, 0, index))
            } else if words.allSatisfy({ name.contains($0) }) {
                ranked.append((row, name.hasPrefix(words[0]) ? 0 : 1, index))
            } else if words.allSatisfy({ name.contains($0) || rest.contains($0) }) {
                ranked.append((row, 2, index))
            }
        }
        var sections: [String] = []
        for entry in ranked where !sections.contains(entry.0.section ?? "") {
            sections.append(entry.0.section ?? "")
        }
        items = []
        var number = 0
        var fallback: Row?
        if let typed = spec.typed, !query.isEmpty {
            let row = Row(id: typed.id, title: typed.title.replacingOccurrences(of: "%@", with: query), subtitle: typed.subtitle, badge: nil, symbol: typed.symbol, tint: typed.tint, section: nil)
            fallback = row
        }
        if let row = fallback, ranked.isEmpty {
            items.append(.row(row, number))
            number += 1
        }
        for section in sections {
            if !section.isEmpty {
                items.append(.header(section))
            }
            for entry in ranked.filter({ ($0.0.section ?? "") == section }).sorted(by: { ($0.1, $0.2) < ($1.1, $1.2) }) {
                items.append(.row(entry.0, number))
                number += 1
            }
        }
        if let row = fallback, !ranked.isEmpty {
            items.append(.row(row, number))
            number += 1
        }
        count.stringValue = number == 1 ? "1 result" : "\(number) results"
        table.reloadData()
        select(firstRow(from: 0, step: 1))
        if items.count > 0 {
            table.scrollRowToVisible(0)
        }
    }

    func firstRow(from start: Int, step: Int) -> Int {
        var index = start
        while index >= 0 && index < items.count {
            if case .row = items[index] {
                return index
            }
            index += step
        }
        return -1
    }

    func select(_ index: Int) {
        guard index >= 0 else {
            table.deselectAll(nil)
            return
        }
        table.selectRowIndexes(IndexSet(integer: index), byExtendingSelection: false)
        table.scrollRowToVisible(index)
    }

    func finish(_ index: Int, action: String) {
        guard index >= 0, index < items.count, case .row(let row, _) = items[index] else {
            return
        }
        finished = true
        let chosen = Chosen(id: row.id, action: action, query: search.stringValue.trimmingCharacters(in: .whitespaces))
        if let data = try? JSONEncoder().encode(chosen) {
            FileHandle.standardOutput.write(data)
            FileHandle.standardOutput.write("\n".data(using: .utf8)!)
        }
        exit(0)
    }

    func pressed(_ event: NSEvent) -> Bool {
        let flags = event.modifierFlags.intersection([.command, .option, .shift, .control])
        switch event.keyCode {
        case 53:
            exit(1)
        case 125:
            select(firstRow(from: table.selectedRow + 1, step: 1) >= 0 ? firstRow(from: table.selectedRow + 1, step: 1) : table.selectedRow)
            return true
        case 126:
            select(firstRow(from: table.selectedRow - 1, step: -1) >= 0 ? firstRow(from: table.selectedRow - 1, step: -1) : table.selectedRow)
            return true
        case 36, 76:
            let key = flags == .command ? "cmd+return" : flags == .option ? "opt+return" : flags == .shift ? "shift+return" : "return"
            if let action = actions.first(where: { $0.key == key }) {
                finish(table.selectedRow, action: action.id)
            }
            return true
        case 51 where flags == .command:
            if let action = actions.first(where: { $0.key == "cmd+delete" }) {
                finish(table.selectedRow, action: action.id)
                return true
            }
            return false
        default:
            break
        }
        if flags == .control, let letter = event.charactersIgnoringModifiers, letter == "n" || letter == "p" {
            let step = letter == "n" ? 1 : -1
            let next = firstRow(from: table.selectedRow + step, step: step)
            select(next >= 0 ? next : table.selectedRow)
            return true
        }
        if flags == .command, let digit = Int(event.charactersIgnoringModifiers ?? ""), digit >= 1, digit <= 9 {
            for (index, item) in items.enumerated() {
                if case .row(_, let number) = item, number == digit - 1 {
                    finish(index, action: actions[0].id)
                }
            }
            return true
        }
        return false
    }

    @objc func clicked() {
        finish(table.clickedRow, action: actions[0].id)
    }

    func controlTextDidChange(_ notification: Notification) {
        refresh()
    }

    func windowDidResignKey(_ notification: Notification) {
        if !finished && Date().timeIntervalSince(opened) > 0.6 {
            exit(1)
        }
    }

    func numberOfRows(in tableView: NSTableView) -> Int {
        items.count
    }

    func tableView(_ tableView: NSTableView, heightOfRow row: Int) -> CGFloat {
        if case .header = items[row] {
            return 28
        }
        return 46
    }

    func tableView(_ tableView: NSTableView, shouldSelectRow row: Int) -> Bool {
        if case .row = items[row] {
            return true
        }
        return false
    }

    func tableView(_ tableView: NSTableView, rowViewForRow row: Int) -> NSTableRowView? {
        SelectedRow()
    }

    func tableView(_ tableView: NSTableView, viewFor tableColumn: NSTableColumn?, row: Int) -> NSView? {
        let cell = NSView()
        switch items[row] {
        case .header(let name):
            let text = label(name.uppercased(), size: 10.5, weight: .semibold, color: .tertiaryLabelColor)
            cell.addSubview(text)
            NSLayoutConstraint.activate([
                text.leadingAnchor.constraint(equalTo: cell.leadingAnchor, constant: 22),
                text.bottomAnchor.constraint(equalTo: cell.bottomAnchor, constant: -5),
            ])
        case .row(let entry, let number):
            let tint = tints[entry.tint ?? ""] ?? .controlAccentColor
            let tile = NSView()
            tile.translatesAutoresizingMaskIntoConstraints = false
            tile.wantsLayer = true
            tile.layer?.cornerRadius = 8
            tile.layer?.backgroundColor = tint.withAlphaComponent(0.2).cgColor
            let glyph = NSImageView()
            glyph.translatesAutoresizingMaskIntoConstraints = false
            glyph.image = NSImage(systemSymbolName: entry.symbol ?? "globe", accessibilityDescription: nil)
            glyph.symbolConfiguration = NSImage.SymbolConfiguration(pointSize: 14, weight: .medium)
            glyph.contentTintColor = tint
            tile.addSubview(glyph)

            let title = label(entry.title, size: 14, weight: .medium, color: .labelColor)
            let texts = NSStackView(views: [title])
            texts.translatesAutoresizingMaskIntoConstraints = false
            texts.orientation = .vertical
            texts.alignment = .leading
            texts.spacing = 1
            if let subtitle = entry.subtitle, !subtitle.isEmpty {
                texts.addArrangedSubview(label(subtitle, size: 12, weight: .regular, color: .secondaryLabelColor))
            }

            let side = NSStackView()
            side.translatesAutoresizingMaskIntoConstraints = false
            side.orientation = .horizontal
            side.spacing = 8
            if let badge = entry.badge, !badge.isEmpty {
                side.addArrangedSubview(label(badge, size: 12, weight: .regular, color: .tertiaryLabelColor))
            }
            if number < 9 {
                side.addArrangedSubview(Capsule(text: "⌘\(number + 1)", mono: true))
            }
            side.setContentCompressionResistancePriority(.required, for: .horizontal)
            side.setContentHuggingPriority(.required, for: .horizontal)

            for view in [tile, texts, side] {
                cell.addSubview(view)
            }
            NSLayoutConstraint.activate([
                tile.leadingAnchor.constraint(equalTo: cell.leadingAnchor, constant: 20),
                tile.centerYAnchor.constraint(equalTo: cell.centerYAnchor),
                tile.widthAnchor.constraint(equalToConstant: 30),
                tile.heightAnchor.constraint(equalToConstant: 30),
                glyph.centerXAnchor.constraint(equalTo: tile.centerXAnchor),
                glyph.centerYAnchor.constraint(equalTo: tile.centerYAnchor),
                texts.leadingAnchor.constraint(equalTo: tile.trailingAnchor, constant: 12),
                texts.centerYAnchor.constraint(equalTo: cell.centerYAnchor),
                texts.trailingAnchor.constraint(lessThanOrEqualTo: side.leadingAnchor, constant: -12),
                side.trailingAnchor.constraint(equalTo: cell.trailingAnchor, constant: -20),
                side.centerYAnchor.constraint(equalTo: cell.centerYAnchor),
            ])
        }
        return cell
    }
}

let input = FileHandle.standardInput.readDataToEndOfFile()
guard let spec = try? JSONDecoder().decode(Spec.self, from: input) else {
    FileHandle.standardError.write("slyb-palette reads a json spec with title and rows on stdin\n".data(using: .utf8)!)
    exit(2)
}
let app = NSApplication.shared
let palette = Palette(spec: spec)
app.delegate = palette
app.setActivationPolicy(.accessory)
app.run()
