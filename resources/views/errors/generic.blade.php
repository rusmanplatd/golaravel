@extends('layouts.app')

@section('title', 'Error ' . $code)

@section('content')
<div class="error-page">
    <div class="error-content">
        <div class="error-code">{{ $code }}</div>
        <div class="error-message">
            <h1>Something went wrong</h1>
            <p>{{ $message }}</p>
            
            @if isset($exception)
                @switch($code)
                    @case(401)
                        <p class="error-description">You need to be authenticated to access this resource.</p>
                        @break
                    @case(403)
                        <p class="error-description">You don't have permission to access this resource.</p>
                        @break
                    @case(404)
                        <p class="error-description">The requested resource could not be found.</p>
                        @break
                    @case(422)
                        <p class="error-description">The request contains invalid data.</p>
                        @break
                    @case(429)
                        <p class="error-description">Too many requests. Please try again later.</p>
                        @break
                    @case(500)
                        <p class="error-description">An internal server error occurred.</p>
                        @break
                    @default
                        <p class="error-description">An unexpected error occurred.</p>
                @endswitch
            @endif
        </div>
        
        <div class="error-actions">
            <a href="/" class="btn btn-primary">Go Home</a>
            <a href="javascript:history.back()" class="btn btn-secondary">Go Back</a>
            @if $code >= 500
                <a href="mailto:support@example.com" class="btn btn-outline">Contact Support</a>
            @endif
        </div>
        
        @if config('app.debug') && isset($debug) && $debug && isset($exception)
            <div class="debug-info">
                <h3>Debug Information</h3>
                <div class="debug-section">
                    <h4>Exception Type:</h4>
                    <pre>{{ get_class($exception) }}</pre>
                </div>
                
                <div class="debug-section">
                    <h4>Message:</h4>
                    <pre>{{ $exception->GetMessage() }}</pre>
                </div>
                
                @if $exception->GetContext()
                    <div class="debug-section">
                        <h4>Context:</h4>
                        <pre>{{ json_encode($exception->GetContext(), JSON_PRETTY_PRINT) }}</pre>
                    </div>
                @endif
                
                @if method_exists($exception, 'GetStack') && $exception->GetStack()
                    <div class="debug-section">
                        <h4>Stack Trace:</h4>
                        <pre>{{ $exception->GetStack() }}</pre>
                    </div>
                @endif
            </div>
        @endif
    </div>
</div>

<style>
    .error-page {
        min-height: 100vh;
        display: flex;
        align-items: center;
        justify-content: center;
        background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        color: white;
        font-family: 'Arial', sans-serif;
        padding: 2rem;
    }
    
    .error-content {
        text-align: center;
        max-width: 800px;
        width: 100%;
    }
    
    .error-code {
        font-size: 6rem;
        font-weight: bold;
        margin-bottom: 1rem;
        text-shadow: 2px 2px 4px rgba(0,0,0,0.3);
        background: linear-gradient(45deg, #ff6b6b, #feca57);
        -webkit-background-clip: text;
        -webkit-text-fill-color: transparent;
        background-clip: text;
    }
    
    .error-message h1 {
        font-size: 2.5rem;
        margin-bottom: 1rem;
        font-weight: 300;
    }
    
    .error-message p {
        font-size: 1.2rem;
        margin-bottom: 1rem;
        opacity: 0.9;
    }
    
    .error-description {
        background: rgba(255,255,255,0.1);
        padding: 1rem;
        border-radius: 8px;
        margin: 1.5rem 0;
        border-left: 4px solid #feca57;
        font-style: italic;
    }
    
    .error-actions {
        margin-top: 2rem;
        display: flex;
        justify-content: center;
        flex-wrap: wrap;
        gap: 1rem;
    }
    
    .btn {
        display: inline-block;
        padding: 0.75rem 1.5rem;
        text-decoration: none;
        border-radius: 6px;
        font-weight: 500;
        transition: all 0.3s ease;
        border: none;
        cursor: pointer;
        font-size: 1rem;
    }
    
    .btn-primary {
        background: linear-gradient(45deg, #007bff, #0056b3);
        color: white;
        box-shadow: 0 4px 15px rgba(0, 123, 255, 0.3);
    }
    
    .btn-primary:hover {
        transform: translateY(-2px);
        box-shadow: 0 6px 20px rgba(0, 123, 255, 0.4);
    }
    
    .btn-secondary {
        background: rgba(255,255,255,0.2);
        color: white;
        border: 1px solid rgba(255,255,255,0.3);
    }
    
    .btn-secondary:hover {
        background: rgba(255,255,255,0.3);
        transform: translateY(-2px);
    }
    
    .btn-outline {
        background: transparent;
        color: white;
        border: 2px solid rgba(255,255,255,0.5);
    }
    
    .btn-outline:hover {
        background: rgba(255,255,255,0.1);
        border-color: white;
        transform: translateY(-2px);
    }
    
    .debug-info {
        margin-top: 3rem;
        text-align: left;
        background: rgba(0,0,0,0.4);
        padding: 2rem;
        border-radius: 12px;
        border: 1px solid rgba(255,255,255,0.1);
        backdrop-filter: blur(10px);
    }
    
    .debug-info h3 {
        margin-top: 0;
        color: #ffd700;
        font-size: 1.5rem;
        border-bottom: 2px solid #ffd700;
        padding-bottom: 0.5rem;
    }
    
    .debug-section {
        margin-bottom: 1.5rem;
    }
    
    .debug-section h4 {
        color: #feca57;
        margin-bottom: 0.5rem;
        font-size: 1.1rem;
    }
    
    .debug-info pre {
        background: rgba(0,0,0,0.6);
        padding: 1rem;
        border-radius: 6px;
        overflow-x: auto;
        font-size: 0.9rem;
        line-height: 1.4;
        border: 1px solid rgba(255,255,255,0.1);
        color: #e0e0e0;
    }
    
    @media (max-width: 768px) {
        .error-code {
            font-size: 4rem;
        }
        
        .error-message h1 {
            font-size: 2rem;
        }
        
        .error-message p {
            font-size: 1rem;
        }
        
        .error-actions {
            flex-direction: column;
            align-items: center;
        }
        
        .btn {
            width: 200px;
        }
        
        .debug-info {
            padding: 1rem;
        }
    }
</style>
@endsection 