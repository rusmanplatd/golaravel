package cmd

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/spf13/cobra"
)

// inspire command
var inspireCmd = &cobra.Command{
	Use:   "inspire",
	Short: "Display an inspiring quote",
	Long:  `Display a random inspiring quote to motivate your development journey.`,
	RunE:  runInspire,
}

func init() {
	rootCmd.AddCommand(inspireCmd)

	// Add flags
	inspireCmd.Flags().StringP("category", "c", "", "Quote category (motivation, programming, success, wisdom)")
	inspireCmd.Flags().BoolP("author", "a", true, "Show quote author")
	inspireCmd.Flags().BoolP("daily", "d", false, "Show daily quote (consistent for the day)")
	inspireCmd.Flags().BoolP("list-categories", "l", false, "List available quote categories")
}

func runInspire(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	category, _ := cmd.Flags().GetString("category")
	showAuthor, _ := cmd.Flags().GetBool("author")
	daily, _ := cmd.Flags().GetBool("daily")
	listCategories, _ := cmd.Flags().GetBool("list-categories")

	if listCategories {
		displayQuoteCategories()
		return nil
	}

	if verbose {
		printInfo("Fetching inspiration...")
	}

	manager := NewInspireManager()
	config := InspireConfig{
		Category:   category,
		ShowAuthor: showAuthor,
		Daily:      daily,
	}

	quote, err := manager.GetQuote(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to get quote: %v", err))
		return err
	}

	displayQuote(quote, verbose)
	return nil
}

// InspireManager handles quote operations
type InspireManager struct{}

func NewInspireManager() *InspireManager {
	return &InspireManager{}
}

// Configuration struct
type InspireConfig struct {
	Category   string
	ShowAuthor bool
	Daily      bool
}

// Quote struct
type Quote struct {
	Text     string `json:"text"`
	Author   string `json:"author"`
	Category string `json:"category"`
	Source   string `json:"source,omitempty"`
}

// Quote collections
var quotes = map[string][]Quote{
	"motivation": {
		{
			Text:     "The way to get started is to quit talking and begin doing.",
			Author:   "Walt Disney",
			Category: "motivation",
		},
		{
			Text:     "Don't be afraid to give up the good to go for the great.",
			Author:   "John D. Rockefeller",
			Category: "motivation",
		},
		{
			Text:     "Innovation distinguishes between a leader and a follower.",
			Author:   "Steve Jobs",
			Category: "motivation",
		},
		{
			Text:     "The future belongs to those who believe in the beauty of their dreams.",
			Author:   "Eleanor Roosevelt",
			Category: "motivation",
		},
		{
			Text:     "Success is not final, failure is not fatal: it is the courage to continue that counts.",
			Author:   "Winston Churchill",
			Category: "motivation",
		},
	},
	"programming": {
		{
			Text:     "Code is like humor. When you have to explain it, it's bad.",
			Author:   "Cory House",
			Category: "programming",
		},
		{
			Text:     "First, solve the problem. Then, write the code.",
			Author:   "John Johnson",
			Category: "programming",
		},
		{
			Text:     "Experience is the name everyone gives to their mistakes.",
			Author:   "Oscar Wilde",
			Category: "programming",
		},
		{
			Text:     "In order to be irreplaceable, one must always be different.",
			Author:   "Coco Chanel",
			Category: "programming",
		},
		{
			Text:     "Java is to JavaScript what car is to Carpet.",
			Author:   "Chris Heilmann",
			Category: "programming",
		},
		{
			Text:     "Any fool can write code that a computer can understand. Good programmers write code that humans can understand.",
			Author:   "Martin Fowler",
			Category: "programming",
		},
		{
			Text:     "Programs must be written for people to read, and only incidentally for machines to execute.",
			Author:   "Harold Abelson",
			Category: "programming",
		},
		{
			Text:     "The best error message is the one that never shows up.",
			Author:   "Thomas Fuchs",
			Category: "programming",
		},
		{
			Text:     "Debugging is twice as hard as writing the code in the first place.",
			Author:   "Brian Kernighan",
			Category: "programming",
		},
		{
			Text:     "Talk is cheap. Show me the code.",
			Author:   "Linus Torvalds",
			Category: "programming",
		},
	},
	"success": {
		{
			Text:     "Success is not the key to happiness. Happiness is the key to success.",
			Author:   "Albert Schweitzer",
			Category: "success",
		},
		{
			Text:     "The only impossible journey is the one you never begin.",
			Author:   "Tony Robbins",
			Category: "success",
		},
		{
			Text:     "Success is walking from failure to failure with no loss of enthusiasm.",
			Author:   "Winston Churchill",
			Category: "success",
		},
		{
			Text:     "Don't be afraid to give up the good to go for the great.",
			Author:   "John D. Rockefeller",
			Category: "success",
		},
		{
			Text:     "The way to achieve your own success is to be willing to help somebody else get it first.",
			Author:   "Iyanla Vanzant",
			Category: "success",
		},
	},
	"wisdom": {
		{
			Text:     "The only true wisdom is in knowing you know nothing.",
			Author:   "Socrates",
			Category: "wisdom",
		},
		{
			Text:     "Yesterday is history, tomorrow is a mystery, today is a gift.",
			Author:   "Eleanor Roosevelt",
			Category: "wisdom",
		},
		{
			Text:     "Be yourself; everyone else is already taken.",
			Author:   "Oscar Wilde",
			Category: "wisdom",
		},
		{
			Text:     "Two things are infinite: the universe and human stupidity; and I'm not sure about the universe.",
			Author:   "Albert Einstein",
			Category: "wisdom",
		},
		{
			Text:     "A room without books is like a body without a soul.",
			Author:   "Marcus Tullius Cicero",
			Category: "wisdom",
		},
	},
	"go": {
		{
			Text:     "Don't communicate by sharing memory, share memory by communicating.",
			Author:   "Rob Pike",
			Category: "go",
		},
		{
			Text:     "Concurrency is not parallelism.",
			Author:   "Rob Pike",
			Category: "go",
		},
		{
			Text:     "Errors are values.",
			Author:   "Rob Pike",
			Category: "go",
		},
		{
			Text:     "Don't just check errors, handle them gracefully.",
			Author:   "Dave Cheney",
			Category: "go",
		},
		{
			Text:     "Make the zero value useful.",
			Author:   "Go Proverbs",
			Category: "go",
		},
		{
			Text:     "interface{} says nothing.",
			Author:   "Go Proverbs",
			Category: "go",
		},
		{
			Text:     "Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.",
			Author:   "Go Proverbs",
			Category: "go",
		},
		{
			Text:     "A little copying is better than a little dependency.",
			Author:   "Go Proverbs",
			Category: "go",
		},
		{
			Text:     "Clear is better than clever.",
			Author:   "Go Proverbs",
			Category: "go",
		},
		{
			Text:     "Reflection is never clear.",
			Author:   "Go Proverbs",
			Category: "go",
		},
	},
	"laravel": {
		{
			Text:     "Elegant syntax, beautiful code.",
			Author:   "Laravel Philosophy",
			Category: "laravel",
		},
		{
			Text:     "The PHP framework for web artisans.",
			Author:   "Laravel Tagline",
			Category: "laravel",
		},
		{
			Text:     "Simplicity is the ultimate sophistication.",
			Author:   "Leonardo da Vinci",
			Category: "laravel",
		},
		{
			Text:     "Code should be expressive and beautiful.",
			Author:   "Taylor Otwell",
			Category: "laravel",
		},
		{
			Text:     "Convention over configuration.",
			Author:   "Laravel Principle",
			Category: "laravel",
		},
	},
}

// Implementation methods
func (im *InspireManager) GetQuote(config InspireConfig) (*Quote, error) {
	var availableQuotes []Quote

	// Collect quotes based on category
	if config.Category != "" {
		if categoryQuotes, exists := quotes[config.Category]; exists {
			availableQuotes = categoryQuotes
		} else {
			return nil, fmt.Errorf("category '%s' not found", config.Category)
		}
	} else {
		// Collect all quotes
		for _, categoryQuotes := range quotes {
			availableQuotes = append(availableQuotes, categoryQuotes...)
		}
	}

	if len(availableQuotes) == 0 {
		return nil, fmt.Errorf("no quotes available")
	}

	// Select quote
	var selectedQuote Quote
	if config.Daily {
		// Use date as seed for consistent daily quote
		now := time.Now()
		seed := int64(now.Year()*10000 + int(now.Month())*100 + now.Day())
		r := rand.New(rand.NewSource(seed))
		selectedQuote = availableQuotes[r.Intn(len(availableQuotes))]
	} else {
		// Random quote
		rand.Seed(time.Now().UnixNano())
		selectedQuote = availableQuotes[rand.Intn(len(availableQuotes))]
	}

	return &selectedQuote, nil
}

// Display functions
func displayQuote(quote *Quote, verbose bool) {
	fmt.Println()
	fmt.Printf("💡 \033[36m\"%s\"\033[0m\n", quote.Text)

	if quote.Author != "" {
		fmt.Printf("   \033[90m— %s\033[0m\n", quote.Author)
	}

	if verbose {
		fmt.Printf("   \033[90m[%s]\033[0m\n", quote.Category)
	}

	fmt.Println()
}

func displayQuoteCategories() {
	fmt.Println("Available quote categories:")
	fmt.Println()

	categories := []string{}
	for category := range quotes {
		categories = append(categories, category)
	}

	// Sort categories
	for i := 0; i < len(categories); i++ {
		for j := i + 1; j < len(categories); j++ {
			if categories[i] > categories[j] {
				categories[i], categories[j] = categories[j], categories[i]
			}
		}
	}

	for _, category := range categories {
		count := len(quotes[category])
		fmt.Printf("  📚 \033[33m%s\033[0m (%d quotes)\n", category, count)
	}

	fmt.Println()
	fmt.Println("Usage: golaravel inspire --category <category>")
}
