import urllib.request
import os
import re

# Directory containing the article files
posts_dir = 'content/posts'

# List all markdown files in the posts directory
markdown_files = [f for f in os.listdir(posts_dir) if f.endswith('.md')]

print(f"Found {len(markdown_files)} articles to verify")
print("=" * 80)

for file in markdown_files:
    file_path = os.path.join(posts_dir, file)
    
    try:
        # Read the markdown file
        with open(file_path, 'r', encoding='utf-8') as f:
            content = f.read()
        
        # Extract frontmatter
        if content.startswith('---'):
            frontmatter_end = content.find('---', 3)
            if frontmatter_end != -1:
                frontmatter = content[3:frontmatter_end]
                
                # Extract title and external_link using regex
                title_match = re.search(r'title:\s*["\'](.*?)["\']', frontmatter)
                link_match = re.search(r'external_link:\s*["\'](.*?)["\']', frontmatter)
                
                title = title_match.group(1) if title_match else 'Untitled'
                external_link = link_match.group(1) if link_match else ''
                
                print(f"Checking: {title}")
                print(f"Link: {external_link}")
                
                if external_link:
                    try:
                        # Send a HEAD request to check if the link is accessible
                        req = urllib.request.Request(external_link, method='HEAD')
                        with urllib.request.urlopen(req, timeout=5) as response:
                            status_code = response.getcode()
                            if status_code < 400:
                                print(f"Link is accessible (status: {status_code})")
                            else:
                                print(f"Link returned status: {status_code}")
                    except Exception as e:
                        print(f"Error checking link: {str(e)}")
                else:
                    print("No external link found")
                
    except Exception as e:
        print(f"Error processing {file}: {str(e)}")
    
    print("-" * 80)
