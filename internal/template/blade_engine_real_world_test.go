package template

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_AdminPanelScenario tests a complete admin panel scenario
func TestBladeEngine_AdminPanelScenario(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Admin layout
	adminLayout := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title', 'Admin Panel')</title>
    <meta name="csrf-token" content="{{ .CSRFToken }}">
    @stack('styles')
</head>
<body class="admin-panel">
    <nav class="sidebar">
        <div class="brand">
            <h2>{{ .AppName }}</h2>
        </div>
        <ul class="nav-menu">
            @foreach(.MenuItems as $item)
                <li class="nav-item @if($item.Active) active @endif">
                    <a href="{{ $item.URL }}" @if($item.Icon) class="has-icon" @endif>
                        @if($item.Icon)<i class="icon-{{ $item.Icon }}"></i>@endif
                        {{ $item.Label }}
                        @if($item.Badge)
                            <span class="badge badge-{{ $item.Badge.Type }}">{{ $item.Badge.Count }}</span>
                        @endif
                    </a>
                    @if($item.Children)
                        <ul class="submenu">
                            @foreach($item.Children as $child)
                                <li><a href="{{ $child.URL }}">{{ $child.Label }}</a></li>
                            @endforeach
                        </ul>
                    @endif
                </li>
            @endforeach
        </ul>
    </nav>
    
    <main class="main-content">
        <header class="topbar">
            <div class="breadcrumbs">
                @foreach(.Breadcrumbs as $index, $crumb)
                    @if($index > 0) / @endif
                    @if($crumb.URL)
                        <a href="{{ $crumb.URL }}">{{ $crumb.Label }}</a>
                    @else
                        <span>{{ $crumb.Label }}</span>
                    @endif
                @endforeach
            </div>
            <div class="user-menu">
                <span>Welcome, {{ .CurrentUser.Name }}</span>
                <a href="/logout">Logout</a>
            </div>
        </header>
        
        @if(.Flash)
            <div class="flash-messages">
                @foreach(.Flash as $type, $messages)
                    @foreach($messages as $message)
                        <div class="alert alert-{{ $type }}">{{ $message }}</div>
                    @endforeach
                @endforeach
            </div>
        @endif
        
        <div class="content">
            @yield('content')
        </div>
    </main>
    
    @stack('scripts')
</body>
</html>`

	// Dashboard page
	dashboardTemplate := `@extends('admin.layout')

@section('title', 'Dashboard')

@section('content')
    <div class="dashboard">
        <div class="stats-grid">
            @foreach(.Stats as $stat)
                <div class="stat-card stat-{{ $stat.Type }}">
                    <div class="stat-icon">
                        <i class="icon-{{ $stat.Icon }}"></i>
                    </div>
                    <div class="stat-content">
                        <h3>{{ $stat.Value }}</h3>
                        <p>{{ $stat.Label }}</p>
                        @if($stat.Change)
                            <small class="change change-{{ $stat.Change.Type }}">
                                {{ $stat.Change.Value }}% {{ $stat.Change.Type }}
                            </small>
                        @endif
                    </div>
                </div>
            @endforeach
        </div>
        
        <div class="dashboard-grid">
            <div class="widget">
                <h3>Recent Orders</h3>
                <table class="table">
                    <thead>
                        <tr>
                            <th>Order ID</th>
                            <th>Customer</th>
                            <th>Amount</th>
                            <th>Status</th>
                            <th>Date</th>
                        </tr>
                    </thead>
                    <tbody>
                        @foreach(.RecentOrders as $order)
                            <tr>
                                <td><a href="/orders/{{ $order.ID }}">#{{ $order.ID }}</a></td>
                                <td>{{ $order.Customer.Name }}</td>
                                <td>${{ $order.Amount | number_format 2 }}</td>
                                <td>
                                    <span class="status status-{{ $order.Status | lower }}">
                                        {{ $order.Status }}
                                    </span>
                                </td>
                                <td>{{ $order.CreatedAt | date "Jan 2, 2006" }}</td>
                            </tr>
                        @endforeach
                    </tbody>
                </table>
            </div>
            
            <div class="widget">
                <h3>System Status</h3>
                <div class="system-status">
                    @foreach(.SystemStatus as $service)
                        <div class="status-item">
                            <span class="status-indicator status-{{ $service.Status }}"></span>
                            <span class="service-name">{{ $service.Name }}</span>
                            <span class="service-uptime">{{ $service.Uptime }}</span>
                        </div>
                    @endforeach
                </div>
            </div>
        </div>
    </div>
@endsection

@push('styles')
    <link rel="stylesheet" href="/css/dashboard.css">
@endpush

@push('scripts')
    <script src="/js/dashboard.js"></script>
@endpush`

	// Add templates
	require.NoError(t, engine.AddTemplate("admin.layout", adminLayout))
	require.NoError(t, engine.AddTemplate("admin.dashboard", dashboardTemplate))

	// Test data
	data := map[string]interface{}{
		"AppName":   "GoLaravel Admin",
		"CSRFToken": "abc123token",
		"CurrentUser": map[string]interface{}{
			"Name": "John Admin",
		},
		"MenuItems": []map[string]interface{}{
			{
				"Label":  "Dashboard",
				"URL":    "/admin",
				"Icon":   "dashboard",
				"Active": true,
			},
			{
				"Label": "Users",
				"URL":   "/admin/users",
				"Icon":  "users",
				"Badge": map[string]interface{}{
					"Type":  "primary",
					"Count": 42,
				},
				"Children": []map[string]interface{}{
					{"Label": "All Users", "URL": "/admin/users"},
					{"Label": "Add User", "URL": "/admin/users/create"},
				},
			},
			{
				"Label": "Orders",
				"URL":   "/admin/orders",
				"Icon":  "shopping-cart",
				"Badge": map[string]interface{}{
					"Type":  "warning",
					"Count": 15,
				},
			},
		},
		"Breadcrumbs": []map[string]interface{}{
			{"Label": "Admin", "URL": "/admin"},
			{"Label": "Dashboard", "URL": nil},
		},
		"Flash": map[string]interface{}{
			"success": []string{"Settings saved successfully"},
			"warning": []string{"Some services are experiencing issues"},
		},
		"Stats": []map[string]interface{}{
			{
				"Type":  "primary",
				"Icon":  "users",
				"Value": "1,234",
				"Label": "Total Users",
				"Change": map[string]interface{}{
					"Type":  "up",
					"Value": 12,
				},
			},
			{
				"Type":  "success",
				"Icon":  "shopping-cart",
				"Value": "$45,678",
				"Label": "Revenue",
				"Change": map[string]interface{}{
					"Type":  "up",
					"Value": 8,
				},
			},
			{
				"Type":  "warning",
				"Icon":  "alert-triangle",
				"Value": "23",
				"Label": "Pending Orders",
				"Change": map[string]interface{}{
					"Type":  "down",
					"Value": 5,
				},
			},
		},
		"RecentOrders": []map[string]interface{}{
			{
				"ID":     "ORD001",
				"Amount": 299.99,
				"Status": "Pending",
				"Customer": map[string]interface{}{
					"Name": "Alice Johnson",
				},
				"CreatedAt": "2024-01-15T10:30:00Z",
			},
			{
				"ID":     "ORD002",
				"Amount": 149.50,
				"Status": "Completed",
				"Customer": map[string]interface{}{
					"Name": "Bob Smith",
				},
				"CreatedAt": "2024-01-15T09:15:00Z",
			},
		},
		"SystemStatus": []map[string]interface{}{
			{
				"Name":   "Database",
				"Status": "healthy",
				"Uptime": "99.9%",
			},
			{
				"Name":   "Cache",
				"Status": "healthy",
				"Uptime": "100%",
			},
			{
				"Name":   "Queue",
				"Status": "warning",
				"Uptime": "95.2%",
			},
		},
	}

	result, err := engine.Render("admin.dashboard", data)
	require.NoError(t, err)

	// Verify admin panel structure
	assert.Contains(t, result, "GoLaravel Admin")
	assert.Contains(t, result, "Welcome, John Admin")
	assert.Contains(t, result, "Dashboard")
	assert.Contains(t, result, "badge badge-primary")
	assert.Contains(t, result, "Settings saved successfully")
	assert.Contains(t, result, "1,234")
	assert.Contains(t, result, "Total Users")
	assert.Contains(t, result, "ORD001")
	assert.Contains(t, result, "Alice Johnson")
	assert.Contains(t, result, "status-pending")
	assert.Contains(t, result, "status-healthy")
}

// TestBladeEngine_ReportingSystemScenario tests a reporting system
func TestBladeEngine_ReportingSystemScenario(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Report layout
	reportLayout := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title') - Reports</title>
    <style>
        .report { font-family: Arial, sans-serif; }
        .report-header { border-bottom: 2px solid #333; padding-bottom: 20px; }
        .report-meta { color: #666; font-size: 12px; }
        .chart { margin: 20px 0; }
        .table { width: 100%; border-collapse: collapse; }
        .table th, .table td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        .table th { background-color: #f2f2f2; }
        .summary { background: #f8f9fa; padding: 15px; margin: 20px 0; }
        @media print { .no-print { display: none; } }
    </style>
</head>
<body class="report">
    <div class="report-header">
        <h1>@yield('title')</h1>
        <div class="report-meta">
            <p>Generated on: {{ .GeneratedAt | date "January 2, 2006 at 3:04 PM" }}</p>
            <p>Report Period: {{ .Period.Start | date "Jan 2, 2006" }} - {{ .Period.End | date "Jan 2, 2006" }}</p>
            @if(.GeneratedBy)
                <p>Generated by: {{ .GeneratedBy.Name }}</p>
            @endif
        </div>
    </div>
    
    <div class="report-content">
        @yield('content')
    </div>
    
    <div class="report-footer no-print">
        <p>This report contains {{ .TotalRecords }} records</p>
        <button onclick="window.print()">Print Report</button>
        <a href="/reports/export?format=pdf">Export as PDF</a>
    </div>
</body>
</html>`

	// Sales report template
	salesReportTemplate := `@extends('reports.layout')

@section('title', 'Sales Report')

@section('content')
    <div class="summary">
        <h2>Executive Summary</h2>
        <div class="summary-grid">
            <div class="summary-item">
                <strong>Total Sales:</strong> ${{ .Summary.TotalSales | number_format 2 }}
            </div>
            <div class="summary-item">
                <strong>Total Orders:</strong> {{ .Summary.TotalOrders | number_format 0 }}
            </div>
            <div class="summary-item">
                <strong>Average Order Value:</strong> ${{ .Summary.AverageOrderValue | number_format 2 }}
            </div>
            <div class="summary-item">
                <strong>Growth Rate:</strong> {{ .Summary.GrowthRate }}%
            </div>
        </div>
    </div>
    
    <div class="chart">
        <h3>Sales by Month</h3>
        <table class="table">
            <thead>
                <tr>
                    <th>Month</th>
                    <th>Sales</th>
                    <th>Orders</th>
                    <th>Growth</th>
                </tr>
            </thead>
            <tbody>
                @foreach(.MonthlySales as $month)
                    <tr>
                        <td>{{ $month.Month }}</td>
                        <td>${{ $month.Sales | number_format 2 }}</td>
                        <td>{{ $month.Orders }}</td>
                        <td class="@if($month.Growth > 0) positive @else negative @endif">
                            {{ $month.Growth }}%
                        </td>
                    </tr>
                @endforeach
            </tbody>
        </table>
    </div>
    
    <div class="section">
        <h3>Top Products</h3>
        <table class="table">
            <thead>
                <tr>
                    <th>Product</th>
                    <th>Units Sold</th>
                    <th>Revenue</th>
                    <th>Avg Price</th>
                </tr>
            </thead>
            <tbody>
                @foreach(.TopProducts as $product)
                    <tr>
                        <td>{{ $product.Name }}</td>
                        <td>{{ $product.UnitsSold }}</td>
                        <td>${{ $product.Revenue | number_format 2 }}</td>
                        <td>${{ $product.AveragePrice | number_format 2 }}</td>
                    </tr>
                @endforeach
            </tbody>
        </table>
    </div>
    
    <div class="section">
        <h3>Regional Performance</h3>
        <table class="table">
            <thead>
                <tr>
                    <th>Region</th>
                    <th>Sales</th>
                    <th>Market Share</th>
                    <th>YoY Growth</th>
                </tr>
            </thead>
            <tbody>
                @foreach(.RegionalData as $region)
                    <tr>
                        <td>{{ $region.Name }}</td>
                        <td>${{ $region.Sales | number_format 2 }}</td>
                        <td>{{ $region.MarketShare }}%</td>
                        <td class="@if($region.YoYGrowth > 0) positive @else negative @endif">
                            {{ $region.YoYGrowth }}%
                        </td>
                    </tr>
                @endforeach
            </tbody>
        </table>
    </div>
@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("reports.layout", reportLayout))
	require.NoError(t, engine.AddTemplate("reports.sales", salesReportTemplate))

	// Test data
	data := map[string]interface{}{
		"GeneratedAt": time.Now(),
		"Period": map[string]interface{}{
			"Start": "2024-01-01",
			"End":   "2024-01-31",
		},
		"GeneratedBy": map[string]interface{}{
			"Name": "System Administrator",
		},
		"TotalRecords": 1250,
		"Summary": map[string]interface{}{
			"TotalSales":        125000.75,
			"TotalOrders":       450,
			"AverageOrderValue": 277.78,
			"GrowthRate":        15.5,
		},
		"MonthlySales": []map[string]interface{}{
			{
				"Month":  "January 2024",
				"Sales":  125000.75,
				"Orders": 450,
				"Growth": 15.5,
			},
			{
				"Month":  "December 2023",
				"Sales":  108000.50,
				"Orders": 390,
				"Growth": -2.3,
			},
		},
		"TopProducts": []map[string]interface{}{
			{
				"Name":         "Premium Widget",
				"UnitsSold":    125,
				"Revenue":      25000.00,
				"AveragePrice": 200.00,
			},
			{
				"Name":         "Standard Widget",
				"UnitsSold":    300,
				"Revenue":      15000.00,
				"AveragePrice": 50.00,
			},
		},
		"RegionalData": []map[string]interface{}{
			{
				"Name":        "North America",
				"Sales":       75000.00,
				"MarketShare": 60.0,
				"YoYGrowth":   12.5,
			},
			{
				"Name":        "Europe",
				"Sales":       35000.00,
				"MarketShare": 28.0,
				"YoYGrowth":   8.2,
			},
			{
				"Name":        "Asia Pacific",
				"Sales":       15000.75,
				"MarketShare": 12.0,
				"YoYGrowth":   25.1,
			},
		},
	}

	result, err := engine.Render("reports.sales", data)
	require.NoError(t, err)

	// Verify report structure
	assert.Contains(t, result, "Sales Report")
	assert.Contains(t, result, "Executive Summary")
	assert.Contains(t, result, "$125,000.75")
	assert.Contains(t, result, "Premium Widget")
	assert.Contains(t, result, "North America")
	assert.Contains(t, result, "15.5%")
	assert.Contains(t, result, "This report contains 1250 records")
}

// TestBladeEngine_MultiLanguageScenario tests internationalization
func TestBladeEngine_MultiLanguageScenario(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Multilingual layout
	multilingualLayout := `<!DOCTYPE html>
<html lang="{{ .CurrentLocale }}">
<head>
    <meta charset="UTF-8">
    <title>@yield('title') - {{ .SiteName }}</title>
    <meta name="description" content="@yield('description', .DefaultDescription)">
    <link rel="stylesheet" href="/css/app.css">
    @if(.IsRTL)
        <link rel="stylesheet" href="/css/rtl.css">
    @endif
</head>
<body @if(.IsRTL) dir="rtl" @endif>
    <nav class="navbar">
        <div class="container">
            <a href="/" class="logo">{{ .SiteName }}</a>
            <ul class="nav-links">
                @foreach(.Navigation as $item)
                    <li><a href="{{ $item.URL }}">{{ $item.Label }}</a></li>
                @endforeach
            </ul>
            <div class="language-switcher">
                @foreach(.AvailableLocales as $locale)
                    <a href="?lang={{ $locale.Code }}" 
                       class="@if($locale.Code == .CurrentLocale) active @endif">
                        {{ $locale.Name }}
                    </a>
                @endforeach
            </div>
        </div>
    </nav>
    
    <main class="main-content">
        @yield('content')
    </main>
    
    <footer class="footer">
        <div class="container">
            <p>&copy; {{ .CurrentYear }} {{ .SiteName }}. {{ .FooterText }}</p>
        </div>
    </footer>
</body>
</html>`

	// Home page template
	homeTemplate := `@extends('layouts.multilingual')

@section('title', .PageTitle)
@section('description', .PageDescription)

@section('content')
    <div class="hero">
        <div class="container">
            <h1>{{ .WelcomeMessage }}</h1>
            <p>{{ .HeroDescription }}</p>
            <a href="/signup" class="btn btn-primary">{{ .CTAText }}</a>
        </div>
    </div>
    
    <div class="features">
        <div class="container">
            <h2>{{ .FeaturesTitle }}</h2>
            <div class="features-grid">
                @foreach(.Features as $feature)
                    <div class="feature">
                        <div class="feature-icon">
                            <i class="icon-{{ $feature.Icon }}"></i>
                        </div>
                        <h3>{{ $feature.Title }}</h3>
                        <p>{{ $feature.Description }}</p>
                    </div>
                @endforeach
            </div>
        </div>
    </div>
    
    <div class="testimonials">
        <div class="container">
            <h2>{{ .TestimonialsTitle }}</h2>
            <div class="testimonials-grid">
                @foreach(.Testimonials as $testimonial)
                    <div class="testimonial">
                        <blockquote>{{ $testimonial.Quote }}</blockquote>
                        <cite>{{ $testimonial.Author }}, {{ $testimonial.Company }}</cite>
                    </div>
                @endforeach
            </div>
        </div>
    </div>
@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("layouts.multilingual", multilingualLayout))
	require.NoError(t, engine.AddTemplate("home", homeTemplate))

	// Test data for different languages
	testCases := []struct {
		name   string
		locale string
		data   map[string]interface{}
		checks []string
	}{
		{
			name:   "English",
			locale: "en",
			data: map[string]interface{}{
				"CurrentLocale":      "en",
				"SiteName":           "GoLaravel",
				"DefaultDescription": "A Laravel-inspired framework for Go",
				"IsRTL":              false,
				"CurrentYear":        2024,
				"FooterText":         "All rights reserved",
				"PageTitle":          "Welcome to GoLaravel",
				"PageDescription":    "Build amazing web applications with Go",
				"WelcomeMessage":     "Welcome to GoLaravel",
				"HeroDescription":    "The Laravel-inspired framework for Go developers",
				"CTAText":            "Get Started",
				"FeaturesTitle":      "Features",
				"TestimonialsTitle":  "What Our Users Say",
				"Navigation": []map[string]interface{}{
					{"URL": "/", "Label": "Home"},
					{"URL": "/docs", "Label": "Documentation"},
					{"URL": "/about", "Label": "About"},
				},
				"AvailableLocales": []map[string]interface{}{
					{"Code": "en", "Name": "English"},
					{"Code": "es", "Name": "Español"},
					{"Code": "ar", "Name": "العربية"},
				},
				"Features": []map[string]interface{}{
					{
						"Icon":        "rocket",
						"Title":       "Fast Development",
						"Description": "Build applications quickly with our intuitive API",
					},
					{
						"Icon":        "shield",
						"Title":       "Secure by Default",
						"Description": "Security best practices built into the framework",
					},
				},
				"Testimonials": []map[string]interface{}{
					{
						"Quote":   "GoLaravel has revolutionized our development process!",
						"Author":  "John Doe",
						"Company": "Tech Corp",
					},
				},
			},
			checks: []string{
				"Welcome to GoLaravel",
				"Get Started",
				"Fast Development",
				"All rights reserved",
				`lang="en"`,
			},
		},
		{
			name:   "Spanish",
			locale: "es",
			data: map[string]interface{}{
				"CurrentLocale":      "es",
				"SiteName":           "GoLaravel",
				"DefaultDescription": "Un framework inspirado en Laravel para Go",
				"IsRTL":              false,
				"CurrentYear":        2024,
				"FooterText":         "Todos los derechos reservados",
				"PageTitle":          "Bienvenido a GoLaravel",
				"PageDescription":    "Construye aplicaciones web increíbles con Go",
				"WelcomeMessage":     "Bienvenido a GoLaravel",
				"HeroDescription":    "El framework inspirado en Laravel para desarrolladores de Go",
				"CTAText":            "Comenzar",
				"FeaturesTitle":      "Características",
				"TestimonialsTitle":  "Lo que dicen nuestros usuarios",
				"Navigation": []map[string]interface{}{
					{"URL": "/", "Label": "Inicio"},
					{"URL": "/docs", "Label": "Documentación"},
					{"URL": "/about", "Label": "Acerca de"},
				},
				"AvailableLocales": []map[string]interface{}{
					{"Code": "en", "Name": "English"},
					{"Code": "es", "Name": "Español"},
					{"Code": "ar", "Name": "العربية"},
				},
				"Features": []map[string]interface{}{
					{
						"Icon":        "rocket",
						"Title":       "Desarrollo Rápido",
						"Description": "Construye aplicaciones rápidamente con nuestra API intuitiva",
					},
				},
				"Testimonials": []map[string]interface{}{
					{
						"Quote":   "¡GoLaravel ha revolucionado nuestro proceso de desarrollo!",
						"Author":  "Juan Pérez",
						"Company": "Tech Corp",
					},
				},
			},
			checks: []string{
				"Bienvenido a GoLaravel",
				"Comenzar",
				"Desarrollo Rápido",
				"Todos los derechos reservados",
				`lang="es"`,
			},
		},
		{
			name:   "Arabic (RTL)",
			locale: "ar",
			data: map[string]interface{}{
				"CurrentLocale":      "ar",
				"SiteName":           "GoLaravel",
				"DefaultDescription": "إطار عمل مستوحى من Laravel لـ Go",
				"IsRTL":              true,
				"CurrentYear":        2024,
				"FooterText":         "جميع الحقوق محفوظة",
				"PageTitle":          "مرحباً بك في GoLaravel",
				"PageDescription":    "اصنع تطبيقات ويب رائعة باستخدام Go",
				"WelcomeMessage":     "مرحباً بك في GoLaravel",
				"HeroDescription":    "إطار العمل المستوحى من Laravel لمطوري Go",
				"CTAText":            "ابدأ الآن",
				"FeaturesTitle":      "الميزات",
				"TestimonialsTitle":  "ما يقوله مستخدمونا",
				"Navigation": []map[string]interface{}{
					{"URL": "/", "Label": "الرئيسية"},
					{"URL": "/docs", "Label": "الوثائق"},
					{"URL": "/about", "Label": "حول"},
				},
				"AvailableLocales": []map[string]interface{}{
					{"Code": "en", "Name": "English"},
					{"Code": "es", "Name": "Español"},
					{"Code": "ar", "Name": "العربية"},
				},
				"Features": []map[string]interface{}{
					{
						"Icon":        "rocket",
						"Title":       "تطوير سريع",
						"Description": "اصنع التطبيقات بسرعة مع واجهة برمجة التطبيقات البديهية",
					},
				},
				"Testimonials": []map[string]interface{}{
					{
						"Quote":   "لقد أحدث GoLaravel ثورة في عملية التطوير لدينا!",
						"Author":  "أحمد محمد",
						"Company": "شركة التقنية",
					},
				},
			},
			checks: []string{
				"مرحباً بك في GoLaravel",
				"ابدأ الآن",
				"تطوير سريع",
				"جميع الحقوق محفوظة",
				`lang="ar"`,
				`dir="rtl"`,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := engine.Render("home", tc.data)
			require.NoError(t, err)

			for _, check := range tc.checks {
				assert.Contains(t, result, check, "Missing expected content for %s", tc.name)
			}
		})
	}
}

// TestBladeEngine_ComplexDataStructures tests handling of complex nested data
func TestBladeEngine_ComplexDataStructures(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template for complex data structures
	complexTemplate := `<div class="complex-data">
    <h1>{{ .Organization.Name }}</h1>
    
    <div class="departments">
        @foreach(.Organization.Departments as $dept)
            <div class="department">
                <h2>{{ $dept.Name }}</h2>
                <p>Budget: ${{ $dept.Budget | number_format 2 }}</p>
                
                <div class="employees">
                    <h3>Employees ({{ $dept.Employees | len }})</h3>
                    @foreach($dept.Employees as $emp)
                        <div class="employee">
                            <h4>{{ $emp.Name }}</h4>
                            <p>Position: {{ $emp.Position }}</p>
                            <p>Salary: ${{ $emp.Salary | number_format 2 }}</p>
                            
                            @if($emp.Skills)
                                <div class="skills">
                                    <strong>Skills:</strong>
                                    @foreach($emp.Skills as $skill)
                                        <span class="skill skill-{{ $skill.Level }}">
                                            {{ $skill.Name }} ({{ $skill.Level }})
                                        </span>
                                    @endforeach
                                </div>
                            @endif
                            
                            @if($emp.Projects)
                                <div class="projects">
                                    <strong>Projects:</strong>
                                    <ul>
                                        @foreach($emp.Projects as $project)
                                            <li>
                                                {{ $project.Name }} - {{ $project.Status }}
                                                @if($project.Deadline)
                                                    (Due: {{ $project.Deadline | date "Jan 2, 2006" }})
                                                @endif
                                            </li>
                                        @endforeach
                                    </ul>
                                </div>
                            @endif
                        </div>
                    @endforeach
                </div>
            </div>
        @endforeach
    </div>
    
    <div class="summary">
        <h2>Organization Summary</h2>
        <ul>
            <li>Total Departments: {{ .Organization.Departments | len }}</li>
            <li>Total Employees: {{ .TotalEmployees }}</li>
            <li>Total Budget: ${{ .TotalBudget | number_format 2 }}</li>
            <li>Average Salary: ${{ .AverageSalary | number_format 2 }}</li>
        </ul>
    </div>
</div>`

	require.NoError(t, engine.AddTemplate("complex", complexTemplate))

	// Complex nested data structure
	data := map[string]interface{}{
		"Organization": map[string]interface{}{
			"Name": "Tech Solutions Inc.",
			"Departments": []map[string]interface{}{
				{
					"Name":   "Engineering",
					"Budget": 500000.00,
					"Employees": []map[string]interface{}{
						{
							"Name":     "Alice Johnson",
							"Position": "Senior Software Engineer",
							"Salary":   95000.00,
							"Skills": []map[string]interface{}{
								{"Name": "Go", "Level": "expert"},
								{"Name": "JavaScript", "Level": "intermediate"},
								{"Name": "Docker", "Level": "advanced"},
							},
							"Projects": []map[string]interface{}{
								{
									"Name":     "API Redesign",
									"Status":   "In Progress",
									"Deadline": "2024-03-15",
								},
								{
									"Name":     "Performance Optimization",
									"Status":   "Completed",
									"Deadline": nil,
								},
							},
						},
						{
							"Name":     "Bob Smith",
							"Position": "DevOps Engineer",
							"Salary":   85000.00,
							"Skills": []map[string]interface{}{
								{"Name": "Kubernetes", "Level": "expert"},
								{"Name": "AWS", "Level": "advanced"},
								{"Name": "Terraform", "Level": "intermediate"},
							},
							"Projects": []map[string]interface{}{
								{
									"Name":     "Infrastructure Migration",
									"Status":   "Planning",
									"Deadline": "2024-06-01",
								},
							},
						},
					},
				},
				{
					"Name":   "Marketing",
					"Budget": 200000.00,
					"Employees": []map[string]interface{}{
						{
							"Name":     "Carol Davis",
							"Position": "Marketing Manager",
							"Salary":   75000.00,
							"Skills": []map[string]interface{}{
								{"Name": "Digital Marketing", "Level": "expert"},
								{"Name": "Analytics", "Level": "advanced"},
							},
							"Projects": []map[string]interface{}{
								{
									"Name":     "Q1 Campaign",
									"Status":   "Active",
									"Deadline": "2024-03-31",
								},
							},
						},
					},
				},
			},
		},
		"TotalEmployees": 3,
		"TotalBudget":    700000.00,
		"AverageSalary":  85000.00,
	}

	result, err := engine.Render("complex", data)
	require.NoError(t, err)

	// Verify complex data structure rendering
	assert.Contains(t, result, "Tech Solutions Inc.")
	assert.Contains(t, result, "Engineering")
	assert.Contains(t, result, "Marketing")
	assert.Contains(t, result, "Alice Johnson")
	assert.Contains(t, result, "Senior Software Engineer")
	assert.Contains(t, result, "$95,000.00")
	assert.Contains(t, result, "skill skill-expert")
	assert.Contains(t, result, "Go (expert)")
	assert.Contains(t, result, "API Redesign")
	assert.Contains(t, result, "In Progress")
	assert.Contains(t, result, "Total Departments: 2")
	assert.Contains(t, result, "Total Employees: 3")
	assert.Contains(t, result, "Total Budget: $700,000.00")
}

// TestBladeEngine_PerformanceWithLargeDatasets tests performance with large datasets
func TestBladeEngine_PerformanceWithLargeDatasets(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template for large dataset
	largeDataTemplate := `<div class="large-dataset">
    <h1>Large Dataset Report</h1>
    <p>Processing {{ .Records | len }} records</p>
    
    <table class="data-table">
        <thead>
            <tr>
                <th>ID</th>
                <th>Name</th>
                <th>Email</th>
                <th>Department</th>
                <th>Salary</th>
                <th>Status</th>
            </tr>
        </thead>
        <tbody>
            @foreach(.Records as $record)
                <tr class="@if($record.Status == 'active') active @else inactive @endif">
                    <td>{{ $record.ID }}</td>
                    <td>{{ $record.Name }}</td>
                    <td>{{ $record.Email }}</td>
                    <td>{{ $record.Department }}</td>
                    <td>${{ $record.Salary | number_format 2 }}</td>
                    <td>
                        <span class="status status-{{ $record.Status }}">
                            {{ $record.Status | title }}
                        </span>
                    </td>
                </tr>
            @endforeach
        </tbody>
    </table>
    
    <div class="summary">
        <h2>Summary Statistics</h2>
        <ul>
            <li>Total Records: {{ .Records | len }}</li>
            <li>Active Records: {{ .ActiveCount }}</li>
            <li>Inactive Records: {{ .InactiveCount }}</li>
            <li>Average Salary: ${{ .AverageSalary | number_format 2 }}</li>
        </ul>
    </div>
</div>`

	require.NoError(t, engine.AddTemplate("large-data", largeDataTemplate))

	// Generate large dataset
	records := make([]map[string]interface{}, 5000)
	departments := []string{"Engineering", "Marketing", "Sales", "HR", "Finance"}
	statuses := []string{"active", "inactive"}

	activeCount := 0
	totalSalary := 0.0

	for i := 0; i < 5000; i++ {
		status := statuses[i%2]
		salary := 50000.0 + float64(i%50000)

		if status == "active" {
			activeCount++
		}
		totalSalary += salary

		records[i] = map[string]interface{}{
			"ID":         fmt.Sprintf("EMP%05d", i+1),
			"Name":       fmt.Sprintf("Employee %d", i+1),
			"Email":      fmt.Sprintf("employee%d@company.com", i+1),
			"Department": departments[i%len(departments)],
			"Salary":     salary,
			"Status":     status,
		}
	}

	data := map[string]interface{}{
		"Records":       records,
		"ActiveCount":   activeCount,
		"InactiveCount": 5000 - activeCount,
		"AverageSalary": totalSalary / 5000,
	}

	// Measure performance
	start := time.Now()
	result, err := engine.Render("large-data", data)
	duration := time.Since(start)

	require.NoError(t, err)

	// Verify content
	assert.Contains(t, result, "Processing 5000 records")
	assert.Contains(t, result, "EMP00001")
	assert.Contains(t, result, "EMP05000")
	assert.Contains(t, result, "Employee 1")
	assert.Contains(t, result, "Employee 5000")
	assert.Contains(t, result, "Total Records: 5000")

	// Performance should be reasonable (adjust threshold as needed)
	assert.Less(t, duration, 5*time.Second, "Large dataset rendering took too long: %v", duration)

	t.Logf("Rendered 5000 records in %v", duration)
}

// TestBladeEngine_RealWorldFormValidation tests form validation scenarios
func TestBladeEngine_RealWorldFormValidation(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Form with validation errors
	validationFormTemplate := `<form method="POST" action="/users" class="validation-form">
    @csrf
    
    <div class="form-group">
        <label for="name">Full Name *</label>
        <input 
            type="text" 
            id="name" 
            name="name" 
            value="{{ .Old.name }}"
            class="form-control @error('name') is-invalid @enderror"
            required
        >
        @error('name')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="email">Email Address *</label>
        <input 
            type="email" 
            id="email" 
            name="email" 
            value="{{ .Old.email }}"
            class="form-control @error('email') is-invalid @enderror"
            required
        >
        @error('email')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="password">Password *</label>
        <input 
            type="password" 
            id="password" 
            name="password" 
            class="form-control @error('password') is-invalid @enderror"
            required
        >
        @error('password')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="password_confirmation">Confirm Password *</label>
        <input 
            type="password" 
            id="password_confirmation" 
            name="password_confirmation" 
            class="form-control @error('password_confirmation') is-invalid @enderror"
            required
        >
        @error('password_confirmation')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="age">Age</label>
        <input 
            type="number" 
            id="age" 
            name="age" 
            value="{{ .Old.age }}"
            class="form-control @error('age') is-invalid @enderror"
            min="18" 
            max="120"
        >
        @error('age')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="country">Country</label>
        <select 
            id="country" 
            name="country" 
            class="form-control @error('country') is-invalid @enderror"
        >
            <option value="">Select a country</option>
            @foreach(.Countries as $code, $name)
                <option value="{{ $code }}" @if(.Old.country == $code) selected @endif>
                    {{ $name }}
                </option>
            @endforeach
        </select>
        @error('country')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <div class="form-check">
            <input 
                type="checkbox" 
                id="terms" 
                name="terms" 
                class="form-check-input @error('terms') is-invalid @enderror"
                @if(.Old.terms) checked @endif
            >
            <label class="form-check-label" for="terms">
                I agree to the <a href="/terms">Terms of Service</a> *
            </label>
            @error('terms')
                <div class="invalid-feedback">{{ .Message }}</div>
            @enderror
        </div>
    </div>
    
    @if(.Errors)
        <div class="alert alert-danger">
            <h4>Please correct the following errors:</h4>
            <ul>
                @foreach(.Errors as $field, $messages)
                    @foreach($messages as $message)
                        <li>{{ $message }}</li>
                    @endforeach
                @endforeach
            </ul>
        </div>
    @endif
    
    <button type="submit" class="btn btn-primary">Create Account</button>
</form>`

	require.NoError(t, engine.AddTemplate("validation-form", validationFormTemplate))

	// Test data with validation errors
	data := map[string]interface{}{
		"Old": map[string]interface{}{
			"name":    "John",
			"email":   "invalid-email",
			"age":     "15",
			"country": "US",
			"terms":   false,
		},
		"Countries": map[string]interface{}{
			"US": "United States",
			"CA": "Canada",
			"UK": "United Kingdom",
		},
		"Errors": map[string]interface{}{
			"name":                  []string{"The name field must be at least 2 characters long"},
			"email":                 []string{"The email field must be a valid email address"},
			"password":              []string{"The password field is required"},
			"password_confirmation": []string{"The password confirmation does not match"},
			"age":                   []string{"You must be at least 18 years old"},
			"terms":                 []string{"You must agree to the terms of service"},
		},
	}

	result, err := engine.Render("validation-form", data)
	require.NoError(t, err)

	// Verify validation form rendering
	assert.Contains(t, result, `value="John"`)
	assert.Contains(t, result, `value="invalid-email"`)
	assert.Contains(t, result, `value="15"`)
	assert.Contains(t, result, `selected`)
	assert.Contains(t, result, `is-invalid`)
	assert.Contains(t, result, "The name field must be at least 2 characters long")
	assert.Contains(t, result, "The email field must be a valid email address")
	assert.Contains(t, result, "The password field is required")
	assert.Contains(t, result, "Please correct the following errors:")
}
