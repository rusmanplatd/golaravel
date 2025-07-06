@extends('layouts.app')

@section('title', 'Page Not Found')

@section('content')
<div class="error-page">
    <div class="error-content">
        <div class="error-code">404</div>
        <div class="error-message">
            <h1>Oops! Page Not Found</h1>
            <p>The page you're looking for doesn't exist or has been moved.</p>
            
            @if isset($exception) && $exception->Resource
                <p class="error-detail">Resource: <code>{{ $exception->Resource }}</code></p>
            @endif
        </div>
        
        <div class="error-actions">
            <a href="/" class="btn btn-primary">Go Home</a>
            <a href="javascript:history.back()" class="btn btn-secondary">Go Back</a>
        </div>
        
        @if config('app.debug') && isset($debug) && $debug
            <div class="debug-info">
                <h3>Debug Information</h3>
                <pre>{{ $exception->GetMessage() }}</pre>
                @if $exception->GetContext()
                    <h4>Context:</h4>
                    <pre>{{ json_encode($exception->GetContext(), JSON_PRETTY_PRINT) }}</pre>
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
    }
    
    .error-content {
        text-align: center;
        max-width: 600px;
        padding: 2rem;
    }
    
    .error-code {
        font-size: 8rem;
        font-weight: bold;
        margin-bottom: 1rem;
        text-shadow: 2px 2px 4px rgba(0,0,0,0.3);
    }
    
    .error-message h1 {
        font-size: 2.5rem;
        margin-bottom: 1rem;
    }
    
    .error-message p {
        font-size: 1.2rem;
        margin-bottom: 1rem;
        opacity: 0.9;
    }
    
    .error-detail {
        background: rgba(255,255,255,0.1);
        padding: 0.5rem 1rem;
        border-radius: 4px;
        margin: 1rem 0;
    }
    
    .error-detail code {
        background: rgba(0,0,0,0.2);
        padding: 0.2rem 0.4rem;
        border-radius: 3px;
        font-family: monospace;
    }
    
    .error-actions {
        margin-top: 2rem;
    }
    
    .btn {
        display: inline-block;
        padding: 0.75rem 1.5rem;
        margin: 0 0.5rem;
        text-decoration: none;
        border-radius: 4px;
        font-weight: 500;
        transition: all 0.3s ease;
    }
    
    .btn-primary {
        background: #007bff;
        color: white;
    }
    
    .btn-primary:hover {
        background: #0056b3;
        transform: translateY(-2px);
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
    
    .debug-info {
        margin-top: 3rem;
        text-align: left;
        background: rgba(0,0,0,0.3);
        padding: 1.5rem;
        border-radius: 8px;
        border: 1px solid rgba(255,255,255,0.1);
    }
    
    .debug-info h3, .debug-info h4 {
        margin-top: 0;
        color: #ffd700;
    }
    
    .debug-info pre {
        background: rgba(0,0,0,0.5);
        padding: 1rem;
        border-radius: 4px;
        overflow-x: auto;
        font-size: 0.9rem;
        line-height: 1.4;
    }
</style>
@endsection 