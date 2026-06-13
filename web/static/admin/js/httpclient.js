document.write('<script type="text/javascript" src="/assets/static/admin/js/jquery.cookie.min.js"><\/script>');

function IsJson(value) {
    if (typeof value !== 'string') {
        return false;
    }
    try {
        var parsed = JSON.parse(value);
        return typeof parsed === 'object' && parsed !== null;
    } catch (err) {
        return false;
    }
}

function AjaxError(response) {
    var status = response.status;
    var message = response.responseText;

    if (status === 401) {
        if (window.frames.length !== parent.frames.length) {
            parent.window.open('/login', '_self');
        } else {
            window.open('/login', '_self');
        }
        return;
    }

    if (IsJson(response.responseText)) {
        var payload = JSON.parse(response.responseText);
        status = payload.code;
        message = payload.message;
    }

    $.alert({
        title: '错误提示',
        icon: 'mdi mdi-alert',
        type: 'red',
        content: '错误码：' + status + '<br/>详细信息：' + message,
    });
}

function AjaxForm(method, url, data, beforeSend, success, error) {
    $.ajax({
        type: method,
        url: url,
        data: data,
        xhrFields: {withCredentials: true},
        beforeSend: beforeSend,
        success: success,
        error: error,
    });
}

function AjaxMultipartForm(method, url, data, beforeSend, success, error) {
    $.ajax({
        type: method,
        url: url,
        data: data,
        cache: false,
        processData: false,
        contentType: false,
        xhrFields: {withCredentials: true},
        beforeSend: beforeSend,
        success: success,
        error: error,
    });
}

function AjaxFormNoAsync(method, url, data, beforeSend, success, error) {
    $.ajax({
        type: method,
        url: url,
        data: data,
        async: false,
        xhrFields: {withCredentials: true},
        beforeSend: beforeSend,
        success: success,
        error: error,
    });
}

function AjaxPostJson(url, data, beforeSend, success, error) {
    $.ajax({
        type: 'POST',
        url: url,
        data: JSON.stringify(data),
        contentType: 'application/json',
        processData: false,
        xhrFields: {withCredentials: true},
        beforeSend: beforeSend,
        success: success,
        error: error,
    });
}
