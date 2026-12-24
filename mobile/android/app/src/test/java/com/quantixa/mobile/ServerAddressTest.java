package com.quantixa.mobile;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNull;

import org.junit.Test;

public class ServerAddressTest {
    @Test public void normalizes() {
        assertEquals("https://q.example.com", ServerAddress.normalize(" Q.example.com/login "));
        assertEquals("http://192.168.1.20:8787", ServerAddress.normalize("http://192.168.1.20:8787/"));
        assertEquals("https://192.168.1.20:8787", ServerAddress.normalize("192.168.1.20:8787"));
        assertEquals("https://q.example.com", ServerAddress.normalize("https://q.example.com:443"));
        assertEquals("http://[::1]:8787", ServerAddress.normalize("http://[::1]:8787"));
    }

    @Test public void rejects() {
        for (String s : new String[] {null, "", "  ", "ftp://x", "javascript://x", "https://", "http://u:p@host", "http://a b", "file:///etc/passwd"}) {
            assertNull(s, ServerAddress.normalize(s));
        }
    }

    @Test public void mapsDemoPaths() {
        assertEquals("demo/index.html", ServerAddress.demoAsset("/"));
        assertEquals("demo/function/tasks/index.html", ServerAddress.demoAsset("/function/tasks"));
        assertEquals("demo/_next/static/a.js", ServerAddress.demoAsset("/_next/static/a.js"));
        assertNull(ServerAddress.demoAsset("/../secret"));
    }

    @Test public void cleansFileNames() {
        assertEquals("_etc_passwd", ServerAddress.fileName("/etc/passwd"));
        assertEquals("quantixa-download", ServerAddress.fileName("..."));
        assertEquals("report.pdf", ServerAddress.fileName("report.pdf"));
    }
}
