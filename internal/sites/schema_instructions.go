package sites

// schemaStructuredInstructions returns the schema.org instructions in their
// structured form. Using this override for sites whose HowToStep entries carry
// names or HowToSection headings keeps the flat instruction list free of
// section headings and step-name labels while preserving them in
// InstructionsStructured.
func schemaStructuredInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	steps := ctx.Schema.StructuredInstructions()
	if len(steps) == 0 {
		return nil, false, nil
	}
	return steps, true, nil
}
