<div class="card user-card mb-3">
    <div class="card-body">
        <div class="row align-items-center">
            <div class="col-md-2 text-center">
                @if(isset($user.avatar) && $user.avatar)
                    <img src="{{ asset('avatars/' . $user.avatar) }}" alt="{{ $user.name }}" class="rounded-circle" width="64" height="64">
                @else
                    <div class="bg-primary text-white rounded-circle d-inline-flex align-items-center justify-content-center" style="width: 64px; height: 64px;">
                        <i class="fas fa-user fa-2x"></i>
                    </div>
                @endif
            </div>
            
            <div class="col-md-6">
                <h5 class="card-title mb-1">{{ $user.name }}</h5>
                <p class="card-text text-muted mb-1">{{ $user.email }}</p>
                
                @isset($user.role)
                    <span class="badge bg-secondary">{{ str_title($user.role) }}</span>
                @endisset
                
                @isset($user.created_at)
                    <small class="text-muted d-block">
                        {{ trans('messages.member_since') }}: {{ date('M Y', $user.created_at) }}
                    </small>
                @endisset
            </div>
            
            <div class="col-md-4 text-end">
                @if(isset($showActions) && $showActions)
                    <div class="btn-group" role="group">
                        <a href="{{ url('/users/' . $user.id) }}" class="btn btn-outline-primary btn-sm">
                            {{ trans('actions.view') }}
                        </a>
                        
                        @if(isset($canEdit) && $canEdit)
                            <a href="{{ url('/users/' . $user.id . '/edit') }}" class="btn btn-outline-secondary btn-sm">
                                {{ trans('actions.edit') }}
                            </a>
                        @endif
                        
                        @if(isset($canDelete) && $canDelete)
                            <button type="button" class="btn btn-outline-danger btn-sm" onclick="confirmDelete('{{ $user.id }}')">
                                {{ trans('actions.delete') }}
                            </button>
                        @endif
                    </div>
                @endif
                
                @isset($user.is_active)
                    <div class="mt-2">
                        @if($user.is_active)
                            <span class="badge bg-success">{{ trans('messages.active') }}</span>
                        @else
                            <span class="badge bg-danger">{{ trans('messages.inactive') }}</span>
                        @endif
                    </div>
                @endisset
            </div>
        </div>
        
        @isset($user.bio)
            @unless(empty($user.bio))
                <div class="row mt-3">
                    <div class="col-12">
                        <p class="card-text">{{ str_limit($user.bio, 150) }}</p>
                    </div>
                </div>
            @endunless
        @endisset
        
        @if(isset($user.skills) && is_array($user.skills) && count($user.skills) > 0)
            <div class="row mt-3">
                <div class="col-12">
                    <h6 class="text-muted mb-2">{{ trans('messages.skills') }}:</h6>
                    @foreach($user.skills as $skill)
                        <span class="badge bg-light text-dark me-1">{{ $skill }}</span>
                    @endforeach
                </div>
            </div>
        @endif
    </div>
</div>

@if(isset($canDelete) && $canDelete)
    <script>
        function confirmDelete(userId) {
            if (confirm('{{ trans('messages.confirm_delete') }}')) {
                // Create and submit delete form
                const form = document.createElement('form');
                form.method = 'POST';
                form.action = '/users/' + userId;
                
                const csrfToken = document.createElement('input');
                csrfToken.type = 'hidden';
                csrfToken.name = '_token';
                csrfToken.value = '{{ csrf_token() }}';
                
                const methodField = document.createElement('input');
                methodField.type = 'hidden';
                methodField.name = '_method';
                methodField.value = 'DELETE';
                
                form.appendChild(csrfToken);
                form.appendChild(methodField);
                document.body.appendChild(form);
                form.submit();
            }
        }
    </script>
@endif 