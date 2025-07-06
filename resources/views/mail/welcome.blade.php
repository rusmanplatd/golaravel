<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Welcome to {{ config('app.name') }}</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background-color: #f8f9fa;
            padding: 20px;
            text-align: center;
            border-radius: 8px;
            margin-bottom: 20px;
        }
        .logo {
            font-size: 24px;
            font-weight: bold;
            color: #007bff;
        }
        .content {
            background-color: #ffffff;
            padding: 30px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .button {
            display: inline-block;
            background-color: #007bff;
            color: white;
            padding: 12px 24px;
            text-decoration: none;
            border-radius: 4px;
            margin: 20px 0;
        }
        .footer {
            text-align: center;
            margin-top: 20px;
            padding-top: 20px;
            border-top: 1px solid #eee;
            color: #666;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">{{ config('app.name') }}</div>
    </div>

    <div class="content">
        <h1>Welcome to {{ config('app.name') }}, {{ $user.name }}!</h1>
        
        <p>Thank you for joining our platform. We're excited to have you on board!</p>
        
        <p>Here's what you can do next:</p>
        <ul>
            <li>Complete your profile setup</li>
            <li>Explore our features</li>
            <li>Connect with other users</li>
            <li>Get started with your first project</li>
        </ul>
        
        @if isset($login_url)
        <p>Click the button below to access your account:</p>
        <a href="{{ $login_url }}" class="button">Access Your Account</a>
        @endif
        
        <p>If you have any questions, feel free to reach out to our support team. We're here to help!</p>
        
        <p>Best regards,<br>
        The {{ config('app.name') }} Team</p>
    </div>

    <div class="footer">
        <p>&copy; {{ date('Y') }} {{ config('app.name') }}. All rights reserved.</p>
        <p>This email was sent to {{ $user.email }}.</p>
    </div>
</body>
</html> 