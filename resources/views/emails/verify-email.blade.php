<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Verify Your Email Address</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f8f9fa;
        }
        .container {
            background-color: white;
            padding: 40px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        }
        .header {
            text-align: center;
            margin-bottom: 30px;
        }
        .logo {
            font-size: 24px;
            font-weight: bold;
            color: #0d6efd;
            margin-bottom: 10px;
        }
        .title {
            font-size: 24px;
            font-weight: 600;
            color: #2c3e50;
            margin-bottom: 20px;
        }
        .content {
            font-size: 16px;
            line-height: 1.8;
            margin-bottom: 30px;
        }
        .button {
            display: inline-block;
            background-color: #0d6efd;
            color: white;
            text-decoration: none;
            padding: 12px 30px;
            border-radius: 5px;
            font-weight: 600;
            text-align: center;
            margin: 20px 0;
        }
        .button:hover {
            background-color: #0b5ed7;
        }
        .alternative-link {
            background-color: #f8f9fa;
            border: 1px solid #dee2e6;
            padding: 15px;
            border-radius: 5px;
            margin: 20px 0;
            font-size: 14px;
            color: #6c757d;
        }
        .footer {
            text-align: center;
            margin-top: 30px;
            padding-top: 20px;
            border-top: 1px solid #dee2e6;
            font-size: 14px;
            color: #6c757d;
        }
        .security-note {
            background-color: #fff3cd;
            border: 1px solid #ffeaa7;
            padding: 15px;
            border-radius: 5px;
            margin: 20px 0;
            font-size: 14px;
        }
        .security-note strong {
            color: #856404;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">{{ config('app.name', 'GoLaravel') }}</div>
            <h1 class="title">Verify Your Email Address</h1>
        </div>

        <div class="content">
            <p>Hello {{ $user.Name }},</p>
            
            <p>Welcome to {{ config('app.name', 'GoLaravel') }}! To complete your registration and start using your account, please verify your email address by clicking the button below:</p>
            
            <div style="text-align: center;">
                <a href="{{ $verification_url }}" class="button">Verify Email Address</a>
            </div>
            
            <p>This verification link will expire in {{ $expires_in }} hours for security purposes.</p>
            
            <div class="alternative-link">
                <strong>If the button doesn't work, copy and paste this link into your browser:</strong><br>
                <a href="{{ $verification_url }}">{{ $verification_url }}</a>
            </div>
            
            <div class="security-note">
                <strong>Security Notice:</strong> If you didn't create an account with us, please ignore this email. Your email address will not be added to our system.
            </div>
        </div>

        <div class="footer">
            <p>
                This email was sent to {{ $user.Email }} because you created an account on {{ config('app.name', 'GoLaravel') }}.
            </p>
            <p>
                If you have any questions, please contact our support team.
            </p>
            <p>
                © {{ date('Y') }} {{ config('app.name', 'GoLaravel') }}. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html> 