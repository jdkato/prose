function CodeBlock() return {} end
function RawBlock() return {} end
function RawInline() return {} end
function Table() return {} end
function Image() return {} end
function Code(el) return pandoc.Str(el.text) end
function Note() return {} end
