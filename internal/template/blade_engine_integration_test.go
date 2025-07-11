package template

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_BlogIntegration tests a complete blog template scenario
func TestBladeEngine_BlogIntegration(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base layout
	baseLayout := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>@yield('title', 'My Blog')</title>
    @stack('styles')
</head>
<body>
    <nav class="navbar">
        <div class="container">
            <a href="/" class="logo">My Blog</a>
            <ul class="nav-links">
                <li><a href="/">Home</a></li>
                <li><a href="/about">About</a></li>
                <li><a href="/contact">Contact</a></li>
            </ul>
        </div>
    </nav>
    
    <main class="main-content">
        @yield('content')
    </main>
    
    <footer class="footer">
        <div class="container">
            <p>&copy; 2024 My Blog. All rights reserved.</p>
        </div>
    </footer>
    
    @stack('scripts')
</body>
</html>`

	// Blog post component
	postComponent := `<article class="blog-post">
    <header class="post-header">
        <h2><a href="/post/{{ .Slug }}">{{ .Title }}</a></h2>
        <div class="post-meta">
            <span class="author">By {{ .Author.Name }}</span>
            <span class="date">{{ .PublishedAt }}</span>
            @if(.Tags)
                <div class="tags">
                    @foreach(.Tags as $tag)
                        <span class="tag">{{ $tag }}</span>
                    @endforeach
                </div>
            @endif
        </div>
    </header>
    
    <div class="post-content">
        {{ .Excerpt }}
    </div>
    
    <footer class="post-footer">
        <a href="/post/{{ .Slug }}" class="read-more">Read More</a>
        @if(.CommentsCount)
            <span class="comments-count">{{ .CommentsCount }} Comments</span>
        @endif
    </footer>
</article>`

	// Sidebar component
	sidebarComponent := `<aside class="sidebar">
    <x-widget title="Recent Posts">
        @foreach(.RecentPosts as $post)
            <div class="recent-post">
                <h4><a href="/post/{{ $post.Slug }}">{{ $post.Title }}</a></h4>
                <small>{{ $post.PublishedAt }}</small>
            </div>
        @endforeach
    </x-widget>
    
    <x-widget title="Categories">
        @foreach(.Categories as $category)
            <div class="category">
                <a href="/category/{{ $category.Slug }}">{{ $category.Name }}</a>
                <span class="count">({{ $category.PostCount }})</span>
            </div>
        @endforeach
    </x-widget>
</aside>`

	// Widget component
	widgetComponent := `<div class="widget">
    <h3 class="widget-title">{{ .Title }}</h3>
    <div class="widget-content">
        {{ .Slot }}
    </div>
</div>`

	// Home page template
	homeTemplate := `@extends('base')

@section('title', 'Home - My Blog')

@section('content')
    <div class="container">
        <div class="row">
            <div class="col-md-8">
                <h1>Latest Posts</h1>
                @foreach(.Posts as $post)
                    <x-blog-post 
                        :title="$post.Title"
                        :slug="$post.Slug"
                        :excerpt="$post.Excerpt"
                        :author="$post.Author"
                        :published-at="$post.PublishedAt"
                        :tags="$post.Tags"
                        :comments-count="$post.CommentsCount" />
                @endforeach
                
                @if(.HasPagination)
                    <div class="pagination">
                        @if(.PreviousPage)
                            <a href="?page={{ .PreviousPage }}" class="prev">Previous</a>
                        @endif
                        @if(.NextPage)
                            <a href="?page={{ .NextPage }}" class="next">Next</a>
                        @endif
                    </div>
                @endif
            </div>
            
            <div class="col-md-4">
                <x-sidebar 
                    :recent-posts="$recentPosts"
                    :categories="$categories" />
            </div>
        </div>
    </div>
@endsection

@push('styles')
    <link rel="stylesheet" href="/css/blog.css">
@endpush

@push('scripts')
    <script src="/js/blog.js"></script>
@endpush`

	// Add all templates
	require.NoError(t, engine.AddTemplate("base", baseLayout))
	require.NoError(t, engine.AddTemplate("components.blog-post", postComponent))
	require.NoError(t, engine.AddTemplate("components.sidebar", sidebarComponent))
	require.NoError(t, engine.AddTemplate("components.widget", widgetComponent))
	require.NoError(t, engine.AddTemplate("home", homeTemplate))

	// Test data
	data := map[string]interface{}{
		"Posts": []map[string]interface{}{
			{
				"Title":   "Getting Started with Go",
				"Slug":    "getting-started-with-go",
				"Excerpt": "Learn the basics of Go programming language...",
				"Author": map[string]interface{}{
					"Name": "John Doe",
				},
				"PublishedAt":   "2024-01-15",
				"Tags":          []string{"go", "programming", "tutorial"},
				"CommentsCount": 5,
			},
			{
				"Title":   "Advanced Go Patterns",
				"Slug":    "advanced-go-patterns",
				"Excerpt": "Explore advanced patterns in Go development...",
				"Author": map[string]interface{}{
					"Name": "Jane Smith",
				},
				"PublishedAt":   "2024-01-10",
				"Tags":          []string{"go", "patterns", "advanced"},
				"CommentsCount": 12,
			},
		},
		"RecentPosts": []map[string]interface{}{
			{
				"Title":       "Latest Go News",
				"Slug":        "latest-go-news",
				"PublishedAt": "2024-01-20",
			},
		},
		"Categories": []map[string]interface{}{
			{
				"Name":      "Programming",
				"Slug":      "programming",
				"PostCount": 15,
			},
			{
				"Name":      "Tutorials",
				"Slug":      "tutorials",
				"PostCount": 8,
			},
		},
		"HasPagination": true,
		"NextPage":      2,
	}

	result, err := engine.Render("home", data)
	require.NoError(t, err)

	// Verify the complete blog structure
	assert.Contains(t, result, `<title>Home - My Blog</title>`)
	assert.Contains(t, result, `<nav class="navbar">`)
	assert.Contains(t, result, `<h1>Latest Posts</h1>`)
	assert.Contains(t, result, `Getting Started with Go`)
	assert.Contains(t, result, `Advanced Go Patterns`)
	assert.Contains(t, result, `By John Doe`)
	assert.Contains(t, result, `By Jane Smith`)
	assert.Contains(t, result, `<span class="tag">go</span>`)
	assert.Contains(t, result, `<span class="tag">programming</span>`)
	assert.Contains(t, result, `5 Comments`)
	assert.Contains(t, result, `12 Comments`)
	assert.Contains(t, result, `<aside class="sidebar">`)
	assert.Contains(t, result, `Recent Posts`)
	assert.Contains(t, result, `Categories`)
	assert.Contains(t, result, `Programming`)
	assert.Contains(t, result, `(15)`)
	assert.Contains(t, result, `<a href="?page=2" class="next">Next</a>`)
	assert.Contains(t, result, `<link rel="stylesheet" href="/css/blog.css">`)
	assert.Contains(t, result, `<script src="/js/blog.js"></script>`)
}

// TestBladeEngine_EcommerceIntegration tests an e-commerce template scenario
func TestBladeEngine_EcommerceIntegration(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Product card component
	productCardComponent := `<div class="product-card">
    <div class="product-image">
        <img src="{{ .Image }}" alt="{{ .Name }}">
        @if(.OnSale)
            <span class="sale-badge">Sale</span>
        @endif
    </div>
    <div class="product-info">
        <h3 class="product-name">{{ .Name }}</h3>
        <p class="product-description">{{ .Description }}</p>
        <div class="product-price">
            @if(.OnSale)
                <span class="original-price">${{ .OriginalPrice }}</span>
                <span class="sale-price">${{ .SalePrice }}</span>
            @else
                <span class="price">${{ .Price }}</span>
            @endif
        </div>
        <div class="product-actions">
            <x-button 
                type="button" 
                variant="primary"
                :data-product-id="$id"
                class="add-to-cart">
                Add to Cart
            </x-button>
            @if(.InStock)
                <span class="stock-status in-stock">In Stock</span>
            @else
                <span class="stock-status out-of-stock">Out of Stock</span>
            @endif
        </div>
    </div>
</div>`

	// Shopping cart component
	cartComponent := `<div class="shopping-cart">
    <h2>Shopping Cart ({{ len(.Items) }})</h2>
    @if(.Items)
        <div class="cart-items">
            @foreach(.Items as $item)
                <div class="cart-item">
                    <img src="{{ $item.Product.Image }}" alt="{{ $item.Product.Name }}">
                    <div class="item-details">
                        <h4>{{ $item.Product.Name }}</h4>
                        <p>Quantity: {{ $item.Quantity }}</p>
                        <p>Price: ${{ $item.Product.Price }}</p>
                        <p>Total: ${{ $item.Total }}</p>
                    </div>
                    <x-button 
                        type="button" 
                        variant="danger"
                        :data-item-id="$item.Id"
                        class="remove-item">
                        Remove
                    </x-button>
                </div>
            @endforeach
        </div>
        <div class="cart-summary">
            <div class="subtotal">Subtotal: ${{ .Subtotal }}</div>
            <div class="tax">Tax: ${{ .Tax }}</div>
            <div class="total">Total: ${{ .Total }}</div>
            <x-button type="button" variant="success" class="checkout">
                Proceed to Checkout
            </x-button>
        </div>
    @else
        <div class="empty-cart">
            <p>Your cart is empty</p>
            <x-button type="button" variant="primary">
                <a href="/products">Continue Shopping</a>
            </x-button>
        </div>
    @endif
</div>`

	// Button component
	buttonComponent := `<button 
    type="{{ .Type | default "button" }}"
    class="btn btn-{{ .Variant | default "primary" }} {{ .Class }}"
    @if(.DataProductId) data-product-id="{{ .DataProductId }}" @endif
    @if(.DataItemId) data-item-id="{{ .DataItemId }}" @endif
    @if(.Disabled) disabled @endif>
    {{ .Slot }}
</button>`

	// Product listing template
	productListingTemplate := `<div class="product-listing">
    <div class="filters">
        <h3>Filters</h3>
        <div class="filter-group">
            <label>Category</label>
            <select name="category">
                <option value="">All Categories</option>
                @foreach(.Categories as $category)
                    <option value="{{ $category.Id }}" @if(.SelectedCategory == $category.Id) selected @endif>
                        {{ $category.Name }}
                    </option>
                @endforeach
            </select>
        </div>
        <div class="filter-group">
            <label>Price Range</label>
            <input type="range" name="price" min="0" max="1000" value="{{ .MaxPrice }}">
        </div>
    </div>
    
    <div class="products">
        <div class="products-header">
            <h2>Products ({{ len(.Products) }})</h2>
            <div class="sort-options">
                <select name="sort">
                    <option value="name">Sort by Name</option>
                    <option value="price">Sort by Price</option>
                    <option value="popularity">Sort by Popularity</option>
                </select>
            </div>
        </div>
        
        <div class="products-grid">
            @foreach(.Products as $product)
                <x-product-card 
                    :id="$product.Id"
                    :name="$product.Name"
                    :description="$product.Description"
                    :image="$product.Image"
                    :price="$product.Price"
                    :original-price="$product.OriginalPrice"
                    :sale-price="$product.SalePrice"
                    :on-sale="$product.OnSale"
                    :in-stock="$product.InStock" />
            @endforeach
        </div>
    </div>
</div>`

	// Add templates
	require.NoError(t, engine.AddTemplate("components.product-card", productCardComponent))
	require.NoError(t, engine.AddTemplate("components.shopping-cart", cartComponent))
	require.NoError(t, engine.AddTemplate("components.button", buttonComponent))
	require.NoError(t, engine.AddTemplate("products", productListingTemplate))

	// Test data
	data := map[string]interface{}{
		"Categories": []map[string]interface{}{
			{"Id": "1", "Name": "Electronics"},
			{"Id": "2", "Name": "Clothing"},
		},
		"SelectedCategory": "1",
		"MaxPrice":         500,
		"Products": []map[string]interface{}{
			{
				"Id":          "1",
				"Name":        "Laptop",
				"Description": "High-performance laptop",
				"Image":       "/images/laptop.jpg",
				"Price":       999.99,
				"OnSale":      false,
				"InStock":     true,
			},
			{
				"Id":            "2",
				"Name":          "Smartphone",
				"Description":   "Latest smartphone",
				"Image":         "/images/phone.jpg",
				"OriginalPrice": 799.99,
				"SalePrice":     599.99,
				"OnSale":        true,
				"InStock":       true,
			},
		},
	}

	result, err := engine.Render("products", data)
	require.NoError(t, err)

	// Verify e-commerce structure
	assert.Contains(t, result, `<div class="product-listing">`)
	assert.Contains(t, result, `<h3>Filters</h3>`)
	assert.Contains(t, result, `Products (2)`)
	assert.Contains(t, result, `<div class="product-card">`)
	assert.Contains(t, result, `<h3 class="product-name">Laptop</h3>`)
	assert.Contains(t, result, `<h3 class="product-name">Smartphone</h3>`)
	assert.Contains(t, result, `<span class="price">$999.99</span>`)
	assert.Contains(t, result, `<span class="original-price">$799.99</span>`)
	assert.Contains(t, result, `<span class="sale-price">$599.99</span>`)
	assert.Contains(t, result, `<span class="sale-badge">Sale</span>`)
	assert.Contains(t, result, `<span class="stock-status in-stock">In Stock</span>`)
	assert.Contains(t, result, `data-product-id="1"`)
	assert.Contains(t, result, `data-product-id="2"`)
}

// TestBladeEngine_DashboardIntegration tests a dashboard template scenario
func TestBladeEngine_DashboardIntegration(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Metric card component
	metricCardComponent := `<div class="metric-card">
    <div class="metric-icon">
        <i class="icon-{{ .Icon }}"></i>
    </div>
    <div class="metric-content">
        <h3 class="metric-value">{{ .Value }}</h3>
        <p class="metric-label">{{ .Label }}</p>
        @if(.Change)
            <div class="metric-change {{ .ChangeType }}">
                <i class="icon-{{ .ChangeIcon }}"></i>
                {{ .Change }}%
            </div>
        @endif
    </div>
</div>`

	// Chart component
	chartComponent := `<div class="chart-container">
    <h3 class="chart-title">{{ .Title }}</h3>
    <div class="chart" data-chart-type="{{ .Type }}" data-chart-data="{{ .Data | json }}">
        <canvas id="chart-{{ .Id }}"></canvas>
    </div>
    @if(.Legend)
        <div class="chart-legend">
            @foreach(.Legend as $item)
                <div class="legend-item">
                    <span class="legend-color" style="background-color: {{ $item.Color }}"></span>
                    <span class="legend-label">{{ $item.Label }}</span>
                </div>
            @endforeach
        </div>
    @endif
</div>`

	// Dashboard template
	dashboardTemplate := `<div class="dashboard">
    <div class="dashboard-header">
        <h1>Dashboard</h1>
        <div class="dashboard-actions">
            <x-button variant="primary">Export Data</x-button>
            <x-button variant="secondary">Settings</x-button>
        </div>
    </div>
    
    <div class="metrics-grid">
        @foreach(.Metrics as $metric)
            <x-metric-card 
                :icon="$metric.Icon"
                :value="$metric.Value"
                :label="$metric.Label"
                :change="$metric.Change"
                :change-type="$metric.ChangeType"
                :change-icon="$metric.ChangeIcon" />
        @endforeach
    </div>
    
    <div class="charts-grid">
        @foreach(.Charts as $chart)
            <x-chart 
                :id="$chart.Id"
                :title="$chart.Title"
                :type="$chart.Type"
                :data="$chart.Data"
                :legend="$chart.Legend" />
        @endforeach
    </div>
    
    <div class="recent-activity">
        <h3>Recent Activity</h3>
        <div class="activity-list">
            @foreach(.Activities as $activity)
                <div class="activity-item">
                    <div class="activity-icon">
                        <i class="icon-{{ $activity.Icon }}"></i>
                    </div>
                    <div class="activity-content">
                        <p class="activity-message">{{ $activity.Message }}</p>
                        <small class="activity-time">{{ $activity.Time }}</small>
                    </div>
                </div>
            @endforeach
        </div>
    </div>
</div>`

	// Add templates
	require.NoError(t, engine.AddTemplate("components.metric-card", metricCardComponent))
	require.NoError(t, engine.AddTemplate("components.chart", chartComponent))
	require.NoError(t, engine.AddTemplate("components.button", `<button class="btn btn-{{ .Variant }}">{{ .Slot }}</button>`))
	require.NoError(t, engine.AddTemplate("dashboard", dashboardTemplate))

	// Test data
	data := map[string]interface{}{
		"Metrics": []map[string]interface{}{
			{
				"Icon":       "users",
				"Value":      "1,234",
				"Label":      "Total Users",
				"Change":     "12",
				"ChangeType": "positive",
				"ChangeIcon": "arrow-up",
			},
			{
				"Icon":       "revenue",
				"Value":      "$45,678",
				"Label":      "Revenue",
				"Change":     "8",
				"ChangeType": "positive",
				"ChangeIcon": "arrow-up",
			},
		},
		"Charts": []map[string]interface{}{
			{
				"Id":    "sales-chart",
				"Title": "Sales Overview",
				"Type":  "line",
				"Data":  []int{10, 20, 30, 40, 50},
				"Legend": []map[string]interface{}{
					{"Color": "#007bff", "Label": "Sales"},
					{"Color": "#28a745", "Label": "Profit"},
				},
			},
		},
		"Activities": []map[string]interface{}{
			{
				"Icon":    "user-plus",
				"Message": "New user registered",
				"Time":    "2 minutes ago",
			},
			{
				"Icon":    "shopping-cart",
				"Message": "New order placed",
				"Time":    "5 minutes ago",
			},
		},
	}

	result, err := engine.Render("dashboard", data)
	require.NoError(t, err)

	// Verify dashboard structure
	assert.Contains(t, result, `<div class="dashboard">`)
	assert.Contains(t, result, `<h1>Dashboard</h1>`)
	assert.Contains(t, result, `<div class="metrics-grid">`)
	assert.Contains(t, result, `<div class="metric-card">`)
	assert.Contains(t, result, `<h3 class="metric-value">1,234</h3>`)
	assert.Contains(t, result, `<p class="metric-label">Total Users</p>`)
	assert.Contains(t, result, `<h3 class="metric-value">$45,678</h3>`)
	assert.Contains(t, result, `<div class="charts-grid">`)
	assert.Contains(t, result, `<h3 class="chart-title">Sales Overview</h3>`)
	assert.Contains(t, result, `data-chart-type="line"`)
	assert.Contains(t, result, `<div class="recent-activity">`)
	assert.Contains(t, result, `New user registered`)
	assert.Contains(t, result, `2 minutes ago`)
}

// TestBladeEngine_ConcurrentRenderingIntegration tests concurrent template rendering
func TestBladeEngine_ConcurrentRenderingIntegration(t *testing.T) {
	engine, _ := createTestEngine(t)
	engine.cacheEnabled = true

	template := `<div class="user">
    <h2>{{ .Name }}</h2>
    <p>{{ .Email }}</p>
    <p>Rendered at: {{ .Timestamp }}</p>
</div>`

	require.NoError(t, engine.AddTemplate("user", template))

	// Test concurrent rendering
	const numGoroutines = 50
	const numRenders = 10

	results := make(chan string, numGoroutines*numRenders)
	errors := make(chan error, numGoroutines*numRenders)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			for j := 0; j < numRenders; j++ {
				data := map[string]interface{}{
					"Name":      "User " + string(rune(id)),
					"Email":     "user" + string(rune(id)) + "@example.com",
					"Timestamp": time.Now().Format(time.RFC3339),
				}

				result, err := engine.Render("user", data)
				if err != nil {
					errors <- err
					return
				}
				results <- result
			}
		}(i)
	}

	// Collect results
	for i := 0; i < numGoroutines*numRenders; i++ {
		select {
		case result := <-results:
			assert.Contains(t, result, `<div class="user">`)
			assert.Contains(t, result, `<h2>User`)
			assert.Contains(t, result, `@example.com`)
		case err := <-errors:
			t.Fatalf("Concurrent rendering failed: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("Concurrent rendering timed out")
		}
	}

	// Verify cache performance
	metrics := engine.GetMetrics()
	assert.Greater(t, metrics.cacheHits, int64(0))
	t.Logf("Cache hits: %d, Cache misses: %d", metrics.cacheHits, metrics.cacheMisses)
}

// BenchmarkBladeEngine_ComplexIntegration benchmarks complex integration scenarios
func BenchmarkBladeEngine_ComplexIntegration(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})
	engine.cacheEnabled = true

	// Set up complex template structure
	baseTemplate := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title')</title>
    @stack('styles')
</head>
<body>
    @yield('content')
    @stack('scripts')
</body>
</html>`

	pageTemplate := `@extends('base')

@section('title', 'Complex Page')

@section('content')
    <div class="container">
        @foreach(.Sections as $section)
            <x-section :title="$section.Title">
                @foreach($section.Items as $item)
                    <x-item :data="$item" />
                @endforeach
            </x-section>
        @endforeach
    </div>
@endsection

@push('styles')
    <link rel="stylesheet" href="app.css">
@endpush`

	sectionComponent := `<section class="section">
    <h2>{{ .Title }}</h2>
    <div class="section-content">
        {{ .Slot }}
    </div>
</section>`

	itemComponent := `<div class="item">
    <h3>{{ .Data.Name }}</h3>
    <p>{{ .Data.Description }}</p>
    @if(.Data.Tags)
        <div class="tags">
            @foreach(.Data.Tags as $tag)
                <span class="tag">{{ $tag }}</span>
            @endforeach
        </div>
    @endif
</div>`

	engine.AddTemplate("base", baseTemplate)
	engine.AddTemplate("page", pageTemplate)
	engine.AddTemplate("components.section", sectionComponent)
	engine.AddTemplate("components.item", itemComponent)

	// Create test data
	data := map[string]interface{}{
		"Sections": make([]map[string]interface{}, 10),
	}

	for i := 0; i < 10; i++ {
		items := make([]map[string]interface{}, 20)
		for j := 0; j < 20; j++ {
			items[j] = map[string]interface{}{
				"Name":        "Item " + string(rune(j)),
				"Description": "Description for item " + string(rune(j)),
				"Tags":        []string{"tag1", "tag2", "tag3"},
			}
		}

		data["Sections"].([]map[string]interface{})[i] = map[string]interface{}{
			"Title": "Section " + string(rune(i)),
			"Items": items,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("page", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}
