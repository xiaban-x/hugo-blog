---
name: "article-generator"
description: "Generates article markdown files from article links. Invoke when user wants to create a new article from a link, with title as filename, current time as date, and cover image generated from title."
---

# Article Generator

This skill generates article markdown files from article links. It creates a new markdown file in the `content/posts` directory with:

- Filename based on the article title
- Current time (including minutes and seconds) as the publication date to ensure proper ordering
- Cover image generated from the article title
- External link to the original article

## Usage

To use this skill, provide an article link. The skill will:
1. Extract the article title from the link
2. Generate a filename based on the title
3. Create a markdown file in the `content/posts` directory
4. Set the current time as the publication date
5. Generate a cover image from the title
6. Add the external link to the frontmatter
7. Verify that the article link is accessible

## Verification

After creating the article, the skill will:
1. Start the Hugo server to preview the blog
2. Check if the external link is accessible
3. Confirm that the article appears in the posts list
4. Verify that clicking the article in the posts list opens the correct external link

## Link Verification Script

A `verify_links.py` script is provided to check if all article links are accessible. This script:

1. Scans all markdown files in the `content/posts` directory
2. Extracts the external link from each article's frontmatter
3. Sends a HEAD request to each link to check its accessibility
4. Reports the status of each link

### Usage

```bash
python verify_links.py
```

This will generate a report showing the accessibility status of all article links.

## Hugo Server for Preview

To verify that articles appear correctly in the posts list and that links work properly, start the Hugo server:

```bash
# From the test directory
..\hugo.exe server
```

The server will start at http://localhost:1313/, where you can:
1. Check if the new article appears in the posts list
2. Verify that clicking the article opens the correct external link
3. Ensure all cover images are displayed properly

## Example

Input:
```
https://blog.csdn.net/weixin_44058951/article/details/159549050?spm=1001.2014.3001.5501
```

Output:
A new file `content/posts/用了 5 年 Mac，今天才知道这些功能... 我之前的时间都去哪了？.md` with:

```markdown
---
title: "用了 5 年 Mac，今天才知道这些功能... 我之前的时间都去哪了？"
date: 2026-04-02T13:45:00Z
external_link: "https://blog.csdn.net/weixin_44058951/article/details/159549050?spm=1001.2014.3001.5501"
cover: "https://trae-api-cn.mchost.guru/api/ide/v1/text_to_image?prompt=用了 5 年 Mac，今天才知道这些功能... 我之前的时间都去哪了？, blog post cover, technology theme&image_size=landscape_16_9"
---
```

## Implementation

The skill uses the following steps:
1. Fetch the article title from the provided link
2. Generate a filename from the title
3. Create the markdown file with frontmatter
4. Set the current date and time
5. Generate a cover image URL using the title (only Chinese and English characters are included in the prompt)
6. Add the external link to the frontmatter