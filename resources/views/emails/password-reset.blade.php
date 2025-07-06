<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Reset Your Password</title>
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
            background-color: #dc3545;
            color: white;
            text-decoration: none;
            padding: 12px 30px;
            border-radius: 5px;
            font-weight: 600;
            text-align: center;
            margin: 20px 0;
        }
        .button:hover {
            background-color: #c82333;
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
            background-color: #f8d7da;
            border: 1px solid #f5c6cb;
            padding: 15px;
            border-radius: 5px;
            margin: 20px 0;
            font-size: 14px;
        }
        .security-note strong {
            color: #721c24;
        }
        .info-box {
            background-color: #d1ecf1;
            border: 1px solid #bee5eb;
            padding: 15px;
            border-radius: 5px;
            margin: 20px 0;
            font-size: 14px;
        }
        .info-box strong {
            color: #0c5460;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">{{ config('app.name', 'GoLaravel') }}</div>
            <h1 class="title">Reset Your Password</h1>
        </div>

        <div class="content">
            <p>Hello {{ $user.Name }},</p>
            
            <p>We received a request to reset your password for your {{ config('app.name', 'GoLaravel') }} account. If you made this request, click the button below to reset your password:</p>
            
            <div style="text-align: center;">
                <a href="{{ $reset_url }}" class="button">Reset Password</a>
            </div>
            
            <p>This password reset link will expire in {{ $expires_in }} hours for security purposes.</p>
            
            <div class="alternative-link">
                <strong>If the button doesn't work, copy and paste this link into your browser:</strong><br>
                <a href="{{ $reset_url }}">{{ $reset_url }}</a>
            </div>
            
            <div class="info-box">
                <strong>What happens next?</strong><br>
                • Click the link above to open the password reset form<br>
                • Enter your new password (minimum 8 characters)<br>
                • Confirm your new password<br>
                • You'll be automatically logged in with your new password
            </div>
            
            <div class="security-note">
                <strong>Security Notice:</strong> If you didn't request a password reset, please ignore this email and your password will remain unchanged. Consider changing your password if you suspect unauthorized access to your account.
            </div>
        </div>

        <div class="footer">
            <p>
                This email was sent to {{ $user.Email }} because a password reset was requested for your account.
            </p>
            <p>
                If you have any questions or concerns, please contact our support team immediately.
            </p>
            <p>
                © {{ date('Y') }} {{ config('app.name', 'GoLaravel') }}. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html> 