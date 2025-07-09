#!/bin/bash

echo "Checking for template syntax errors..."

echo "=== Checking for missing {{end}} tags ==="
find resources/views -name "*.html" -exec grep -Hn "{{if\|{{range\|{{with" {} \; | while read line; do
    file=$(echo "$line" | cut -d: -f1)
    linenum=$(echo "$line" | cut -d: -f2)
    content=$(echo "$line" | cut -d: -f3-)
    
    # Count opening and closing tags in the file
    opens=$(grep -c "{{if\|{{range\|{{with" "$file")
    closes=$(grep -c "{{end}}" "$file")
    
    if [ "$opens" -ne "$closes" ]; then
        echo "MISMATCH in $file: $opens opens, $closes closes"
    fi
done

echo ""
echo "=== Checking for unclosed @section blocks ==="
find resources/views -name "*.html" -exec grep -Hn "@section" {} \; | while read line; do
    file=$(echo "$line" | cut -d: -f1)
    
    sections=$(grep -c "@section" "$file")
    endsections=$(grep -c "@endsection" "$file")
    
    if [ "$sections" -ne "$endsections" ]; then
        echo "MISMATCH in $file: $sections @section, $endsections @endsection"
    fi
done

echo ""
echo "=== Files with potential issues ==="
find resources/views -name "*.html" -exec sh -c '
    file="$1"
    opens=$(grep -c "{{if\|{{range\|{{with" "$file")
    closes=$(grep -c "{{end}}" "$file")
    sections=$(grep -c "@section" "$file")
    endsections=$(grep -c "@endsection" "$file")
    
    if [ "$opens" -ne "$closes" ] || [ "$sections" -ne "$endsections" ]; then
        echo "$file: opens=$opens closes=$closes sections=$sections endsections=$endsections"
    fi
' _ {} \; 