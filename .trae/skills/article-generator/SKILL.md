---
name: "article-generator"
description: "Generates article markdown files from article links. Invoke when user wants to create a new article from a link, with title as filename, current time as date, and cover image generated from title."
---

# Article Generator

This skill generates article markdown files from article links. It creates a new markdown file in the `content/posts` directory with:

- Filename based on the article title
- Current time as the publication date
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