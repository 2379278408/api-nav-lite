(function (global) {
  function escapeHtml(value) {
    if (value === null || value === undefined) {
      return '';
    }

    return String(value)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function safeUrl(value) {
    if (!value) {
      return '';
    }

    try {
      var url = new URL(value, global.location.origin);
      if (url.protocol === 'http:' || url.protocol === 'https:') {
        return url.href;
      }
    } catch (error) {
      return '';
    }

    return '';
  }

  function sanitizeStyle(value) {
    if (!value) {
      return '';
    }

    var normalized = String(value).replace(/\s+/g, ' ').trim();
    if (!normalized) {
      return '';
    }

    if (/expression\s*\(|url\s*\(|javascript\s*:|@import/i.test(normalized)) {
      return '';
    }

    return normalized;
  }

  function sanitizeHtmlWithOptions(html, options) {
    if (!html) {
      return '';
    }

    options = options || {};
    var parser = new DOMParser();
    var doc = parser.parseFromString(String(html), 'text/html');
    var allowedTags = options.allowedTags || {
      A: true,
      B: true,
      BLOCKQUOTE: true,
      BR: true,
      CODE: true,
      EM: true,
      H1: true,
      H2: true,
      H3: true,
      H4: true,
      H5: true,
      H6: true,
      HR: true,
      I: true,
      IMG: true,
      LI: true,
      OL: true,
      P: true,
      PRE: true,
      STRONG: true,
      TABLE: true,
      TBODY: true,
      TD: true,
      TH: true,
      THEAD: true,
      TR: true,
      UL: true
    };
    var blockedTags = options.blockedTags || {
      IFRAME: true,
      LINK: true,
      META: true,
      OBJECT: true,
      SCRIPT: true,
      STYLE: true
    };
    var urlAttrs = options.urlAttrs || { href: true, src: true };
    var allowedAttrs = options.allowedAttrs || {
      alt: true,
      title: true,
      target: true,
      colspan: true,
      rowspan: true
    };
    var allowClassAttr = !!options.allowClassAttr;
    var allowStyleAttr = !!options.allowStyleAttr;
    var treeWalker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_ELEMENT);
    var nodes = [];
    var current;

    while ((current = treeWalker.nextNode())) {
      nodes.push(current);
    }

    nodes.forEach(function (node) {
      if (blockedTags[node.tagName]) {
        node.remove();
        return;
      }

      if (!allowedTags[node.tagName]) {
        var parent = node.parentNode;
        while (node.firstChild) {
          parent.insertBefore(node.firstChild, node);
        }
        parent.removeChild(node);
        return;
      }

      Array.prototype.slice.call(node.attributes).forEach(function (attr) {
        var name = attr.name.toLowerCase();
        if (name.indexOf('on') === 0) {
          node.removeAttribute(attr.name);
          return;
        }

        if (name === 'style') {
          if (!allowStyleAttr) {
            node.removeAttribute(attr.name);
            return;
          }
          var safeStyle = sanitizeStyle(attr.value);
          if (!safeStyle) {
            node.removeAttribute(attr.name);
            return;
          }
          node.setAttribute('style', safeStyle);
          return;
        }

        if (name === 'class') {
          if (!allowClassAttr) {
            node.removeAttribute(attr.name);
          }
          return;
        }

        if (urlAttrs[name]) {
          var sanitized = safeUrl(attr.value);
          if (!sanitized) {
            node.removeAttribute(attr.name);
            return;
          }
          node.setAttribute(attr.name, sanitized);
          if (name === 'href') {
            node.setAttribute('rel', 'noopener noreferrer');
          }
          return;
        }

        if (!allowedAttrs[name]) {
          node.removeAttribute(attr.name);
        }
      });
    });

    return doc.body.innerHTML;
  }

  function sanitizeHtml(html) {
    return sanitizeHtmlWithOptions(html);
  }

  function sanitizeAdHtml(html) {
    return sanitizeHtmlWithOptions(html, {
      allowedTags: {
        A: true,
        ARTICLE: true,
        B: true,
        BLOCKQUOTE: true,
        BR: true,
        CODE: true,
        DIV: true,
        EM: true,
        FIGCAPTION: true,
        FIGURE: true,
        H1: true,
        H2: true,
        H3: true,
        H4: true,
        H5: true,
        H6: true,
        HR: true,
        I: true,
        IMG: true,
        LI: true,
        OL: true,
        P: true,
        PICTURE: true,
        PRE: true,
        SECTION: true,
        SMALL: true,
        SOURCE: true,
        SPAN: true,
        STRONG: true,
        SUB: true,
        SUP: true,
        TABLE: true,
        TBODY: true,
        TD: true,
        TH: true,
        THEAD: true,
        TR: true,
        U: true,
        UL: true
      },
      allowedAttrs: {
        alt: true,
        title: true,
        target: true,
        colspan: true,
        rowspan: true,
        width: true,
        height: true,
        loading: true,
	        decoding: true
      },
      allowClassAttr: true,
      allowStyleAttr: true,
	      urlAttrs: { href: true, src: true }
    });
  }

  global.mcSanitize = {
    escapeHtml: escapeHtml,
    safeUrl: safeUrl,
    sanitizeHtml: sanitizeHtml,
    sanitizeAdHtml: sanitizeAdHtml
  };
})(window);
