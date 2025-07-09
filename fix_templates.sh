#!/bin/bash

# Script to fix template inheritance syntax
# This script will find all @section blocks and replace their closing {{end}} with @endsection

echo "Fixing template inheritance syntax..."

# Find all HTML template files
find resources/views -name "*.html" | while read file; do
    echo "Processing: $file"
    
    # Use perl to do multi-line replacement
    # This regex matches @section("name") followed by content (including newlines) and ending with {{end}}
    # It replaces only the {{end}} that closes the @section block
    perl -i -0pe 's/(@section\s*\([^)]+\).*?){{end}}/$1@endsection/gs' "$file"
    
    echo "  - Fixed @section blocks"
done

echo "Template fixing complete!" 