from django.http import HttpResponse

def home(request):
    return HttpResponse("""
            <html>
                    <head>
                                <title>My Django Website</title>
                                        </head>
                                                <body>
                                                            <h1>Welcome to My Django Website!</h1>
                                                                        <h2>TMS Foundation IT Assignment</h2>
                                                                                    <p>This website is running using Django and Docker.</p>
                                                                                            </body>
                                                                                                    </html>
                                                                                                        """)