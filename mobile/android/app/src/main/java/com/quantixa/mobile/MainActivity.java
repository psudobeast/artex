package com.quantixa.mobile;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ContentValues;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.Insets;
import android.graphics.Typeface;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.provider.MediaStore;
import android.text.InputType;
import android.util.Base64;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.inputmethod.EditorInfo;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.MimeTypeMap;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.SslErrorHandler;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import java.io.ByteArrayInputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

/** Connects to a QUANTIXA server and shows its console, or shows the bundled demo. */
public class MainActivity extends Activity {
    private static final String DEMO_ORIGIN = "https://demo.quantixa.invalid";
    private static final int PICK_FILE = 1;

    // The console saves files through blob: links, which WebView cannot download.
    // This keeps each blob until the link is clicked and hands its bytes to the app.
    private static final String DOWNLOAD_HOOK =
        "(function(){if(window.__qxHook||!window.QuantixaFiles)return;window.__qxHook=true;var m=new Map();"
        + "var c=URL.createObjectURL;URL.createObjectURL=function(o){var u=c.call(URL,o);"
        + "if(o instanceof Blob){m.set(u,o);setTimeout(function(){m.delete(u)},60000)}return u};"
        + "function save(a){var b=m.get(a.href);if(!b||!a.hasAttribute('download'))return false;"
        + "var r=new FileReader();r.onload=function(){var s=String(r.result);"
        + "QuantixaFiles.save(a.download||'',b.type||'',s.slice(s.indexOf(',')+1))};r.readAsDataURL(b);return true}"
        + "var k=HTMLAnchorElement.prototype.click;HTMLAnchorElement.prototype.click=function(){if(!save(this))k.call(this)};"
        + "document.addEventListener('click',function(e){var a=e.target.closest&&e.target.closest('a[download]');"
        + "if(a&&save(a))e.preventDefault()},true)})()";

    private SharedPreferences prefs;
    private FrameLayout root;
    private WebView web;
    private String origin;
    private ValueCallback<Uri[]> filePicker;

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        prefs = getSharedPreferences("app", MODE_PRIVATE);
        root = new FrameLayout(this);
        root.setBackgroundColor(getColor(R.color.brand));
        root.setOnApplyWindowInsetsListener((v, in) -> {
            if (Build.VERSION.SDK_INT >= 30) {
                Insets i = in.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
                v.setPadding(i.left, i.top, i.right, i.bottom);
                return WindowInsets.CONSUMED;
            }
            v.setPadding(in.getSystemWindowInsetLeft(), in.getSystemWindowInsetTop(), in.getSystemWindowInsetRight(), in.getSystemWindowInsetBottom());
            return in.consumeSystemWindowInsets();
        });
        setContentView(root);
        if (Build.VERSION.SDK_INT < 29 && checkSelfPermission(Manifest.permission.WRITE_EXTERNAL_STORAGE) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[] {Manifest.permission.WRITE_EXTERNAL_STORAGE}, 2);
        }
        if (Build.VERSION.SDK_INT >= 33) {
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(0, this::goBack);
        }
        String saved = prefs.getString("server", null);
        if (saved != null && prefs.getBoolean("connected", false)) open(saved);
        else showConnect(null);
    }

    // ---- connect screen ----

    private void showConnect(String error) {
        closeWeb();
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        box.setPadding(dp(24), dp(32), dp(24), dp(32));

        ImageView logo = new ImageView(this);
        logo.setImageResource(R.drawable.logo_mark);
        box.addView(logo, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(176)));

        TextView title = text(getString(R.string.app_name), 28, Color.WHITE);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        title.setGravity(Gravity.CENTER);
        title.setLetterSpacing(0.12f);
        box.addView(title);
        TextView tag = text(getString(R.string.tagline), 15, 0xCCFFFFFF);
        tag.setGravity(Gravity.CENTER);
        box.addView(tag, margins(4, 28));

        if (error != null) {
            TextView e = text(error, 15, 0xFF7F1D1D);
            e.setBackgroundColor(0xFFFEE2E2);
            e.setPadding(dp(12), dp(10), dp(12), dp(10));
            box.addView(e, margins(0, 16));
        }

        TextView label = text(getString(R.string.server_label), 14, Color.WHITE);
        box.addView(label, margins(0, 6));
        EditText url = new EditText(this);
        url.setId(View.generateViewId());
        label.setLabelFor(url.getId());
        url.setHint(R.string.server_hint);
        url.setText(prefs.getString("server", ""));
        url.setSingleLine(true);
        url.setTextSize(16);
        url.setTextColor(0xFF111827);
        url.setHintTextColor(0xFF6B7280);
        url.setBackgroundColor(Color.WHITE);
        url.setPadding(dp(14), dp(14), dp(14), dp(14));
        url.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        url.setImeOptions(EditorInfo.IME_ACTION_GO);
        // A hardware Enter key reports both its press and its release.
        url.setOnEditorActionListener((v, a, k) -> {
            if (k == null || k.getAction() == KeyEvent.ACTION_DOWN) connect(url);
            return true;
        });
        box.addView(url, margins(0, 14));

        Button go = new Button(this);
        go.setText(R.string.connect);
        go.setAllCaps(false);
        go.setTextSize(16);
        go.setTextColor(getColor(R.color.brand));
        go.setOnClickListener(v -> connect(url));
        box.addView(go, margins(0, 20));

        Button demo = new Button(this, null, android.R.attr.borderlessButtonStyle);
        demo.setText(R.string.demo);
        demo.setAllCaps(false);
        demo.setTextSize(16);
        demo.setTextColor(Color.WHITE);
        demo.setOnClickListener(v -> open(DEMO_ORIGIN));
        box.addView(demo);
        TextView note = text(getString(R.string.demo_note), 13, 0xCCFFFFFF);
        note.setGravity(Gravity.CENTER);
        box.addView(note);

        ScrollView scroll = new ScrollView(this);
        scroll.setFillViewport(true);
        scroll.addView(box);
        root.removeAllViews();
        root.addView(scroll);
    }

    private void connect(EditText field) {
        String server = ServerAddress.normalize(field.getText().toString());
        if (server == null) {
            field.setError(getString(R.string.bad_address));
            return;
        }
        if (server.startsWith("https://")) {
            open(server);
            return;
        }
        new AlertDialog.Builder(this).setTitle(R.string.http_title).setMessage(R.string.http_body)
            .setNegativeButton(R.string.cancel, null)
            .setPositiveButton(R.string.continue_anyway, (d, w) -> open(server)).show();
    }

    // ---- console ----

    private void open(String server) {
        closeWeb();
        origin = server;
        boolean demo = DEMO_ORIGIN.equals(server);
        if (!demo) prefs.edit().putString("server", server).putBoolean("connected", true).apply();

        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        s.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        CookieManager.getInstance().setAcceptThirdPartyCookies(web, false);
        web.addJavascriptInterface(new Files(), "QuantixaFiles");
        web.setWebViewClient(new Client(demo));
        web.setWebChromeClient(new Chrome());

        LinearLayout bar = new LinearLayout(this);
        bar.setGravity(Gravity.CENTER_VERTICAL);
        bar.setPadding(dp(16), 0, dp(4), 0);
        TextView where = text(demo ? getString(R.string.demo_bar) : Uri.parse(server).getAuthority(), 14, Color.WHITE);
        where.setSingleLine(true);
        where.setEllipsize(android.text.TextUtils.TruncateAt.END);
        bar.addView(where, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        bar.addView(barButton(R.string.reload, v -> web.reload()));
        bar.addView(barButton(R.string.change_server, v -> disconnect(null)));

        LinearLayout page = new LinearLayout(this);
        page.setOrientation(LinearLayout.VERTICAL);
        page.addView(bar, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(48)));
        page.addView(web, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        root.removeAllViews();
        root.addView(page);
        web.loadUrl(server + (demo ? "/function/tasks/" : "/"));
    }

    private void disconnect(String error) {
        prefs.edit().putBoolean("connected", false).apply();
        showConnect(error);
    }

    private void closeWeb() {
        if (filePicker != null) {
            filePicker.onReceiveValue(null);
            filePicker = null;
        }
        if (web == null) return;
        root.removeAllViews();
        web.stopLoading();
        web.destroy();
        web = null;
        origin = null;
    }

    private void goBack() {
        if (web != null && web.canGoBack()) web.goBack();
        else finish();
    }

    @SuppressWarnings("deprecation")
    @Override public void onBackPressed() { goBack(); }

    @Override protected void onDestroy() {
        closeWeb();
        super.onDestroy();
    }

    private final class Client extends WebViewClient {
        private final boolean demo;

        Client(boolean demo) { this.demo = demo; }

        @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
            Uri u = r.getUrl();
            if (origin != null && origin.equals(ServerAddress.origin(u.toString()))) return false;
            if (!r.isForMainFrame()) return false;
            // Links in findings come from tested targets: open web links only, and outside the console.
            String scheme = u.getScheme();
            if (r.hasGesture() && ("https".equals(scheme) || "http".equals(scheme))) {
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, u).addCategory(Intent.CATEGORY_BROWSABLE));
                } catch (ActivityNotFoundException e) {
                    toast(getString(R.string.no_app));
                }
            }
            return true;
        }

        @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) {
            if (!demo) return null;
            // The demo is offline: serve bundled files and refuse every other request.
            boolean bundled = DEMO_ORIGIN.equals(ServerAddress.origin(r.getUrl().toString()));
            String asset = bundled ? ServerAddress.demoAsset(r.getUrl().getPath()) : null;
            try {
                if (asset == null) throw new IOException("outside the demo");
                InputStream in = getAssets().open(asset);
                String mime = mime(asset);
                boolean isText = mime.startsWith("text/") || mime.equals("application/json");
                return new WebResourceResponse(mime, isText ? "utf-8" : null, in);
            } catch (IOException e) {
                return new WebResourceResponse("text/plain", "utf-8", 404, "Not Found", java.util.Collections.emptyMap(), new ByteArrayInputStream(new byte[0]));
            }
        }

        @Override public void onPageStarted(WebView v, String url, android.graphics.Bitmap icon) {
            v.evaluateJavascript(DOWNLOAD_HOOK, null);
        }

        @Override public void onPageFinished(WebView v, String url) {
            v.evaluateJavascript(DOWNLOAD_HOOK, null);
        }

        @Override public void onReceivedError(WebView v, WebResourceRequest r, WebResourceError e) {
            if (r.isForMainFrame() && v == web) fail(getString(R.string.load_failed, origin, e.getDescription()));
        }

        @Override public void onReceivedSslError(WebView v, SslErrorHandler h, SslError e) {
            h.cancel();
            if (v == web && origin != null && origin.equals(ServerAddress.origin(e.getUrl()))) fail(getString(R.string.tls_failed, origin));
        }

        // Android ends the page process when memory is short. Without this the whole app would close.
        @Override public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) {
            WebView gone = v;
            root.post(() -> { if (web == gone) disconnect(getString(R.string.page_stopped)); });
            return true;
        }

        // Leaving the WebView from inside its own callback is not allowed, so do it afterwards.
        private void fail(String message) {
            WebView failed = web;
            root.post(() -> { if (web == failed) disconnect(message); });
        }
    }

    private static String mime(String path) {
        String ext = path.substring(path.lastIndexOf('.') + 1);
        switch (ext) {
            case "html": return "text/html";
            case "js": return "text/javascript";
            case "css": return "text/css";
            case "json": return "application/json";
            case "svg": return "image/svg+xml";
            case "woff2": return "font/woff2";
            default:
                String m = MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext);
                return m == null ? "application/octet-stream" : m;
        }
    }

    private final class Chrome extends WebChromeClient {
        @Override public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams p) {
            if (filePicker != null) filePicker.onReceiveValue(null);
            filePicker = cb;
            Intent i = new Intent(Intent.ACTION_GET_CONTENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*")
                .putExtra(Intent.EXTRA_ALLOW_MULTIPLE, p.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE);
            try {
                startActivityForResult(i, PICK_FILE);
            } catch (ActivityNotFoundException e) {
                filePicker = null;
                return false;
            }
            return true;
        }
    }

    @Override protected void onActivityResult(int request, int result, Intent data) {
        if (request != PICK_FILE || filePicker == null) return;
        Uri[] uris = null;
        if (result == RESULT_OK && data != null) {
            if (data.getClipData() != null) {
                uris = new Uri[data.getClipData().getItemCount()];
                for (int i = 0; i < uris.length; i++) uris[i] = data.getClipData().getItemAt(i).getUri();
            } else if (data.getData() != null) {
                uris = new Uri[] {data.getData()};
            }
        }
        filePicker.onReceiveValue(uris);
        filePicker = null;
    }

    /** The only object pages can call. It can add a file to Downloads and nothing else. */
    private final class Files {
        @JavascriptInterface public void save(String name, String type, String base64) {
            String file = ServerAddress.fileName(name);
            try {
                byte[] bytes = Base64.decode(base64, Base64.DEFAULT);
                write(file, type, bytes);
                runOnUiThread(() -> toast(getString(R.string.saved, file)));
            } catch (IOException | RuntimeException e) {
                runOnUiThread(() -> toast(getString(R.string.save_failed)));
            }
        }
    }

    private void write(String name, String type, byte[] bytes) throws IOException {
        if (Build.VERSION.SDK_INT < 29) {
            File dir = Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS);
            dir.mkdirs();
            File f = new File(dir, name);
            for (int i = 1; f.exists(); i++) f = new File(dir, i + "-" + name);
            try (OutputStream out = new FileOutputStream(f)) { out.write(bytes); }
            return;
        }
        ContentValues v = new ContentValues();
        v.put(MediaStore.Downloads.DISPLAY_NAME, name);
        int semi = type.indexOf(';');
        String mime = (semi < 0 ? type : type.substring(0, semi)).trim();
        v.put(MediaStore.Downloads.MIME_TYPE, mime.isEmpty() ? "application/octet-stream" : mime);
        Uri uri = getContentResolver().insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v);
        if (uri == null) throw new IOException("no download entry");
        try (OutputStream out = getContentResolver().openOutputStream(uri)) {
            if (out == null) throw new IOException("no stream");
            out.write(bytes);
        } catch (IOException e) {
            getContentResolver().delete(uri, null, null);
            throw e;
        }
    }

    // ---- small view helpers ----

    private int dp(int v) { return Math.round(v * getResources().getDisplayMetrics().density); }

    private TextView text(String s, int sp, int color) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(sp);
        t.setTextColor(color);
        return t;
    }

    private Button barButton(int label, View.OnClickListener l) {
        Button b = new Button(this, null, android.R.attr.borderlessButtonStyle);
        b.setText(label);
        b.setAllCaps(false);
        b.setTextColor(Color.WHITE);
        b.setMinWidth(0);
        b.setMinimumWidth(0);
        b.setPadding(dp(12), 0, dp(12), 0);
        b.setOnClickListener(l);
        return b;
    }

    private LinearLayout.LayoutParams margins(int top, int bottom) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        p.setMargins(0, dp(top), 0, dp(bottom));
        return p;
    }

    private void toast(String s) { Toast.makeText(this, s, Toast.LENGTH_LONG).show(); }
}
