package engine

import (
	"os"

	"ruleengine/models"

	"github.com/hyperjumptech/grule-rule-engine/ast"
	"github.com/hyperjumptech/grule-rule-engine/builder"
	"github.com/hyperjumptech/grule-rule-engine/engine"
	"github.com/hyperjumptech/grule-rule-engine/pkg"
)

func ApplyRules(order *models.Order) error {
	// Load rule file
	ruleFile := "./rules/discount_rules.grl"
	ruleBytes, err := os.ReadFile(ruleFile)
	if err != nil {
		return err
	}

	// Build knowledge base
	lib := ast.NewKnowledgeLibrary()
	rb := builder.NewRuleBuilder(lib)
	resource := pkg.NewBytesResource(ruleBytes)
	err = rb.BuildRuleFromResource("DiscountRules", "1.0.0", resource)
	if err != nil {
		return err
	}

	knowledgeBase, err := lib.NewKnowledgeBaseInstance("DiscountRules", "1.0.0")
	if err != nil {
		return err
	}
	// Create data context
	dataCtx := ast.NewDataContext()
	err = dataCtx.Add("Order", order)
	if err != nil {
		return err
	}

	// Run engine
	gruleEngine := engine.NewGruleEngine()
	err = gruleEngine.Execute(dataCtx, knowledgeBase)
	if err != nil {
		return err
	}

	// Set final price
	order.FinalPrice = order.Price - order.Discount
	return nil
}
