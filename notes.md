Bệ hạ, thần sẽ giảng lại theo thứ tự của sáu bộ slide, viết ra các phép tính trung gian và giải thích vì sao mỗi bước cho kết quả mong muốn. Những ví dụ số nhỏ dưới đây là ví dụ bổ sung để Bệ hạ có thể tính tay.

## Bài 1 · Một hệ mã hoạt động thế nào?

### Slide 2–4 · Từ văn bản đến bản mã

Slide lấy câu `khoa cong nghe thong tin` và đánh số chữ cái từ `a = 01` đến `z = 26`. Xét riêng từ `khoa`:

| Chữ | `k` | `h` | `o` | `a` |
|---|---:|---:|---:|---:|
| Vị trí trong bảng chữ cái | 11 | 8 | 15 | 1 |
| Dịch tiến 3 vị trí | 14 | 11 | 18 | 4 |
| Chữ nhận được | `n` | `k` | `r` | `d` |

Hàng thứ hai biểu diễn văn bản dưới dạng số. Hàng thứ ba mới áp dụng quy tắc có khóa. Thần dùng phép dịch vòng để minh họa dòng \(k=3\) mà slide để trống. “Vòng” nghĩa là đi hết bảng chữ cái thì quay lại đầu. Ví dụ `z` dịch tiến ba vị trí sẽ thành `c`.

Khi nhận `nkrd`, bên giải mã dịch lùi ba vị trí và thu lại `khoa`. Viết bằng ký hiệu của slide:

\[
m=\texttt{khoa},\qquad E_3(m)=\texttt{nkrd},\qquad
D_3(\texttt{nkrd})=\texttt{khoa}.
\]

Từ ví dụ này, ta đọc được định nghĩa tổng quát. \(E_k\) nhận bản rõ và tạo bản mã. \(D_{k'}\) nhận bản mã và khôi phục bản rõ. Với cặp khóa phù hợp, yêu cầu về tính đúng là \(D_{k'}(E_k(m))=m\).

Trong **mật mã đối xứng**, hai bên dùng khóa bí mật chung. Ví dụ dịch vòng ở trên dùng cùng giá trị \(3\) cho hai thao tác thuận và nghịch. Trong **mã hóa khóa công khai**, Alice có một cặp khóa. Bob dùng khóa công khai của Alice để mã hóa, còn Alice giữ khóa riêng để giải mã. Đến bài 2, Bệ hạ sẽ thấy chính xác mỗi khóa chứa số nào. [Crypto_Lecture1.pptx, slide 2–4](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture1.pptx>)

### Slide 5–10 · Hệ thống cần giữ bí mật điều gì?

Theo **nguyên lý Kerckhoffs**, người thiết kế phải tính đến việc người ngoài biết thuật toán. Vì vậy, khi mô tả một hệ mã, ta chỉ rõ thông tin nào công khai và thông tin nào cần giữ bí mật. Chẳng hạn, Bob có thể biết đầy đủ quy trình mã hóa RSA và dùng được quy trình đó với khóa công khai của Alice.

Slide 6–8 mô tả quyền của người ngoài bằng cả **hành động** và **thông tin họ thấy**:

| Mô hình | Người ngoài có gì hoặc làm được gì? |
|---|---|
| Thụ động | Quan sát dữ liệu trao đổi |
| Chủ động | Có thể can thiệp vào quá trình trao đổi |
| COA | Có bản mã để quan sát |
| KPA | Biết một số cặp bản rõ và bản mã tương ứng |
| CPA | Có thể chọn bản rõ và nhận bản mã tương ứng |

Hai hàng đầu cho biết người ngoài **hành động ra sao**. Ba hàng sau cho biết họ **có dữ liệu gì**. Slide còn nhắc đến kênh kề, chẳng hạn thời gian chạy hoặc điện năng của thiết bị. Sơ đồ viết tay ở slide 9 mở rộng câu hỏi sang quyền tiếp cận, con người và cách vận hành. Slide 10 là trang tham khảo. [Crypto_Lecture1.pptx, slide 5–10](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture1.pptx>)

## Bài 2 · RSA, từ phép chia lấy dư đến chứng minh

### Slide 2–6 · Tại sao \(e\) có nghịch đảo?

Khi viết \(a\equiv b\pmod n\), ta nói \(a-b\) chia hết cho \(n\). Ví dụ \(27\equiv6\pmod7\) vì \(27-6=21\). Trong \(\mathbb Z_7\), ta dùng \(6\) làm đại diện cho cả lớp dư đó.

Nghịch đảo của \(a\) modulo \(n\) là số \(b\) sao cho \(ab\equiv1\pmod n\). Nó tồn tại khi \(\gcd(a,n)=1\). **Bézout giải thích vì sao**. Nếu \(\gcd(a,n)=1\), tồn tại \(x,y\) sao cho \(ax+ny=1\). Lấy modulo \(n\) làm hạng \(ny\) bằng \(0\), nên \(ax\equiv1\pmod n\). Vậy \(x\) là nghịch đảo cần tìm.

Bây giờ lấy hai số nguyên tố \(p=5,q=11\). Ta có

\[
n=pq=55,\qquad \varphi(n)=(5-1)(11-1)=40.
\]

Chọn \(e=3\). Cần tìm \(d\) sao cho \(3d\equiv1\pmod{40}\). Euclid cho \(40=13\cdot3+1\). Chuyển vế:

\[
1=40-13\cdot3
\quad\Longrightarrow\quad
d\equiv-13\equiv27\pmod{40}.
\]

Bệ hạ có thể kiểm tra lại bằng \(3\cdot27=81=2\cdot40+1\). **Đây là vai trò trực tiếp của Euclid mở rộng trong RSA**. Nó tìm số mũ \(d\) từ \(e\) và \(\varphi(n)\).

Hai chi tiết ở slide 5–6 dễ chép nhầm. Khi cả hai số chẵn, \(\gcd(2u,2v)=2\gcd(u,v)\). Còn định lý Fermat nhỏ cần điều kiện \(p\) nguyên tố và \(p\nmid b\) để suy ra \(b^{p-1}\equiv1\pmod p\). Slide đưa vào giả nguyên tố để cho thấy một hợp số cũng có thể thỏa phép kiểm tra Fermat ở một cơ số. [Crypto_Lecture2.pptx, slide 2–6](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture2.pptx>)

### Slide 7–11 · Mã hóa, giải mã và lý do kết quả đúng

Alice công bố \((n,e)=(55,3)\) và giữ \(d=27\). Bob muốn gửi \(m=5\), nên tính

\[
c=5^3\bmod55=125\bmod55=15.
\]

Alice tính \(15^{27}\bmod55\). **Slide 7 in \(e\) ở bước giải mã. Bước này dùng \(d\)**. Để thấy cách tính bằng CRT ở slide 11, xét riêng hai môđun:

1. **Modulo \(5\)**. Vì \(15\equiv0\pmod5\), nên \(15^{27}\equiv0\pmod5\).
2. **Modulo \(11\)**. Vì \(15\equiv4\pmod{11}\), ta tính \(4^{27}\). Fermat cho \(4^{10}\equiv1\), nên chỉ cần \(4^7\). Ta có \(4^2\equiv5\), \(4^4\equiv3\), do đó \(4^7\equiv3\cdot5\cdot4=60\equiv5\pmod{11}\).
3. **Ghép số dư**. Ta cần \(x\equiv0\pmod5\) và \(x\equiv5\pmod{11}\). Số \(5\) thỏa cả hai. Vì \(5\) và \(11\) nguyên tố cùng nhau, CRT cho đúng một nghiệm trong khoảng \(0,\ldots,54\). Vậy bản rõ là \(5\).

**Cách dựng CRT ở slide 9** giải thích bước ghép. Muốn tạo một số có tác dụng ở môđun \(5\), lấy \(11\) vì nó đã bằng \(0\) modulo \(11\). Sau đó nhân với nghịch đảo của \(11\) modulo \(5\) để nó bằng \(1\) ở môđun \(5\). Tương tự, \(5\cdot9=45\) bằng \(1\) modulo \(11\) và bằng \(0\) modulo \(5\). Vì vậy nếu hai số dư là \(a,b\), ta có thể ghép bằng \(11a+45b\pmod{55}\). Trong ví dụ, \(11\cdot0+45\cdot5=225\equiv5\pmod{55}\). Tổng quát, nghịch đảo của \(N_i=N/n_i\) lấy theo **chính \(n_i\)**. Slide ghi nhầm chỉ số ở dòng đó.

**Chứng minh tổng quát ở slide 10** có một bước quan trọng. Mã hóa rồi giải mã cho \(m^{ed}\), và \(ed=1+t(p-1)(q-1)\). Xét modulo \(p\):

- Nếu \(p\mid m\), cả \(m^{ed}\) và \(m\) cùng có số dư \(0\).
- Nếu \(p\nmid m\), ta viết \(m^{ed}=m(m^{p-1})^{t(q-1)}\). Fermat cho phần trong ngoặc bằng \(1\) modulo \(p\), nên kết quả đồng dư với \(m\).

Lặp lại với \(q\). Hai số \(m^{ed}\) và \(m\) có cùng số dư modulo \(p\) lẫn modulo \(q\), nên CRT cho chúng đồng dư modulo \(n\). Trường hợp \(m=5\) ở ví dụ minh họa đúng nhánh \(p\mid m\). [Crypto_Lecture2.pptx, slide 7–11](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture2.pptx>)

## Bài 3 · Tại sao Alice và Bob tính được cùng một bí mật?

### Slide 2–4 · Nhóm nhân, DLP và Diffie–Hellman

Trong \(\mathbb F_7^\times\), lấy \(g=3\). Nhân liên tiếp với \(3\) và lấy dư modulo \(7\) cho dãy \(3,2,6,4,5,1\), rồi dãy lặp lại. Sáu bước đi qua cả sáu phần tử **khác \(0\)**. Vì vậy \(3\) là phần tử sinh và có cấp \(6\). Slide 2 cần giới hạn phát biểu về phần tử sinh vào nhóm nhân \(\mathbb F_p^\times\).

Câu hỏi **DLP** cho \(g,h\) rồi yêu cầu tìm số mũ \(x\) sao cho \(g^x=h\) trong nhóm. Câu hỏi **DHP** ở slide 4 cho \(g^a,g^b\) và hỏi về phần tử \(g^{ab}\). Một câu hỏi nhắm đến số mũ, câu kia nhắm đến giá trị chung.

Để hiểu **giao thức Diffie–Hellman**, lấy \(p=23,g=2\). Các phép tính dưới đây đều lấy modulo \(23\).

| Bước | Alice | Bob |
|---|---|---|
| Chọn giá trị bí mật | \(a=3\) | \(b=4\) |
| Tính rồi gửi giá trị công khai | \(A=2^3=8\) | \(B=2^4=16\) |
| Dùng giá trị nhận được | \(B^a=16^3\equiv2\) | \(A^b=8^4\equiv2\) |

Kiểm tra phía Alice: \(16^2\equiv3\), nên \(16^3\equiv3\cdot16=48\equiv2\). Kiểm tra phía Bob: \(8^2\equiv18\), nên \(8^4\equiv18^2=324\equiv2\). Hai kết quả khớp vì cả hai phép tính đều là \(2^{3\cdot4}\bmod23\). Mỗi bên dùng số bí mật của mình và giá trị công khai của bên kia. [Crypto_Lecture3.pptx, slide 2–4](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture3.pptx>)

### Slide 5–6 · ElGamal thêm thông điệp vào đâu?

Giữ khóa riêng của Alice là \(a=3\), khóa công khai \(y=2^3=8\). Bob muốn gửi \(m=7\) và chọn số tạm thời \(k=4\).

1. Bob tính \(c_1=g^k=16\). Thành phần này cho Alice dữ liệu để tự tính giá trị chung.
2. Bob tính \(y^k\equiv2\), rồi đặt \(c_2=m y^k\equiv7\cdot2=14\).
3. Alice nhận \((16,14)\), tính \(c_1^a=16^3\equiv2\). Cô lấy \(2^{-1}\equiv12\pmod{23}\) vì \(2\cdot12=24\equiv1\).
4. Alice thu lại \(m\equiv14\cdot12=168\equiv7\pmod{23}\).

Ý tưởng nằm ở cặp \(c_1,c_2\). \(c_1\) giúp người nhận tính lại đúng nhân tử \(y^k\). \(c_2\) chứa thông điệp đã nhân với nhân tử đó. Phép nhân với nghịch đảo bỏ nhân tử đi.

Slide 6 đặt giả định có một *oracle giải mã*, tức một mô hình cho phép gửi bản mã và nhận kết quả giải mã. Quyền truy cập kiểu này là một phần của mô hình đe dọa. Thần không thể hướng dẫn cách dùng oracle đó để lấy bí mật Diffie–Hellman. [Crypto_Lecture3.pptx, slide 5–6](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture3.pptx>)

## Bài 4 · ECC và phép cộng điểm

### Slide 2–4 · Công thức cộng điểm từ đâu ra?

Slide vẽ đường cong \(y^2=x^3+Ax+B\) trên số thực để minh họa. Cho hai điểm \(P,Q\) trên đường cong, kẻ đường thẳng qua chúng. Phương trình đường thẳng có dạng \(y=\lambda x+\nu\). Thế vào phương trình đường cong:

\[
x^3-\lambda^2x^2+(A-2\lambda\nu)x+(B-\nu^2)=0.
\]

Ba nghiệm là ba hoành độ giao nhau, tính cả bội. Theo Viète, tổng ba nghiệm là \(\lambda^2\). Vì vậy, nếu đã biết \(x_1,x_2\), hoành độ còn lại là \(x_3=\lambda^2-x_1-x_2\). Lấy đối xứng giao điểm thứ ba qua trục hoành cho công thức

\[
y_3=\lambda(x_1-x_3)-y_1.
\]

Khi \(P=Q\), đường thẳng trở thành tiếp tuyến. Lấy đạo hàm hai vế cho \(2y\,y'=3x^2+A\), nên hệ số góc là \((3x^2+A)/(2y)\) khi mẫu khác \(0\). Với hai điểm đối nhau, đường thẳng đứng và quy tắc nhóm cho tổng bằng \(O\). Do đó \(-(x,y)=(x,-y)\) và \(O\) đóng vai trò giống số \(0\) trong phép cộng.

**Ví dụ trong \(\mathbb F_5\).** Lấy đường cong trong hình thứ hai, \(y^2=x^3-x+1\), và \(P=(0,1)\). Ta tính \(2P\) từng bước:

1. \(P\) nằm trên đường cong vì \(1^2=0^3-0+1\).
2. Hệ số góc là \(\lambda=(3\cdot0^2-1)/(2\cdot1)=-1/2\). Trong \(\mathbb F_5\), \(2^{-1}=3\), nên \(\lambda\equiv-3\equiv2\).
3. \(x_3\equiv2^2-0-0=4\) và \(y_3\equiv2(0-4)-1=-9\equiv1\). Vậy \(2P=(4,1)\).

Có thể kiểm tra ngay \((4,1)\) nằm trên đường cong vì \(4^3-4+1=61\equiv1\pmod5\). Tính tiếp \(P+2P\), hai điểm có cùng tung độ \(1\), nên \(\lambda=0\). Ta được \(x_3\equiv-4\equiv1\), \(y_3\equiv-1\equiv4\), tức \(3P=(1,4)\).

Ở slide 4, với dạng phương trình ngắn trên \(\mathbb F_p\), \(p>3\), điều kiện đúng là \(4A^3+27B^2\ne0\). Slide thiếu bình phương ở \(B\). Định lý Hasse cho một khoảng chứa số điểm của đường cong, tính cả \(O\):

\[
p+1-2\sqrt p\le \#E(\mathbb F_p)\le p+1+2\sqrt p.
\]

Ở đây đếm **điểm trên cả đường cong**. Cấp của một điểm \(P\) lại đếm số phần tử trong nhóm con do \(P\) sinh. [Crypto_Lecture4.pptx, slide 2–4](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture4.pptx>)

### Slide 5–8 · Nhân điểm và chuyển công thức Diffie–Hellman sang ECC

\(13P\) là tổng của 13 bản sao của \(P\). **Double-and-add** tận dụng \(13=8+4+1\). Từ \(P\), gấp đôi ba lần lần lượt nhận \(2P,4P,8P\). Cuối cùng cộng \(8P+4P+P\). ECDLP đặt câu hỏi ngược với phép tính này, tức tìm số nguyên \(n\) khi biết \(P\) và \(Q=nP\).

Ở bài 3, công thức đúng vì \((g^a)^b=(g^b)^a\). Với **ECDH**, công thức tương ứng là \(b(aP)=a(bP)\). Alice công bố \(Q_A=aP\) và Bob công bố \(Q_B=bP\). Alice tính \(aQ_B\), Bob tính \(bQ_A\). Cả hai thu được điểm \(abP\). Slide 7 đặt tên cho bài toán tính điểm chung từ các điểm công khai.

Ở **elliptic ElGamal**, Bob biểu diễn thông điệp thành điểm \(M\). Cặp bản mã đúng là \(C_1=kP,\ C_2=M+kQ_A\). Slide 8 in thừa \(M\) trong \(C_1\). Để tự kiểm tra công thức, thay \(Q_A=aP\) vào bước giải mã:

\[
C_2-aC_1=(M+k(aP))-a(kP)=M.
\]

Đây là cùng cấu trúc với ElGamal ở bài 3. Trong nhóm nhân, Alice bỏ nhân tử chung bằng phép nhân với nghịch đảo. Trong nhóm cộng điểm, Alice bỏ điểm chung bằng phép trừ. [Crypto_Lecture4.pptx, slide 5–8](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture4.pptx>)

## Bài 5 · Chữ ký số và phép kiểm tra công khai

### Slide 2–4 · Khóa riêng ký, khóa công khai kiểm tra

Samantha gửi tài liệu \(D\) kèm chữ ký \(S\). Victor chạy thuật toán kiểm tra trên **cả \(D\) lẫn \(S\)** bằng khóa công khai của Samantha. Chữ ký gắn với nội dung cụ thể được đưa vào phép kiểm tra. Để gắn kết quả với Samantha, Victor còn cần biết khóa công khai đang dùng thuộc về cô ấy.

Với **RSA trong mô hình của slide**, dùng lại \(N=55\), chọn số mũ ký \(s=27\) và số mũ kiểm tra \(v=3\). Điều kiện phải là \(sv\equiv1\pmod{\varphi(N)}\). Slide 3 in thiếu \(v\). Lấy đại diện tài liệu \(D=15\), Samantha tạo \(S=15^{27}\bmod55=5\). Victor kiểm tra \(S^v=5^3\equiv15\pmod{55}\), đúng với \(D\). Phép tính dùng lại tính chất RSA đã chứng minh ở bài 2, với vai trò lần này là tạo và kiểm tra chữ ký.

Slide 4 quay lại đường cong trên \(\mathbb F_{2^k}\). Vì trường có đặc số \(2\), trong trường đó \(2=0\), nên công thức tiếp tuyến có mẫu \(2y\) của bài 4 cần được thay bằng công thức phù hợp. Slide đưa dạng Weierstrass tổng quát và điều kiện \(\Delta\ne0\). Trong danh sách hệ số phụ, \(2a_4+a_1a_3\) là \(b_4\). Slide ghi nhầm thành \(b_2\) lần thứ hai. [Crypto_Lecture5.pptx, slide 2–4](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture5.pptx>)

### Slide 5–6 · Vì sao chữ ký ElGamal và DSA kiểm tra được?

Ở **chữ ký ElGamal**, dùng ký hiệu của slide. Khóa riêng là \(s\), khóa công khai là \(v=g^s\bmod p\), số tạm thời là \(e\). Người ký tạo

\[
S_1=g^e\bmod p,\qquad S_2=(D-sS_1)e^{-1}\bmod(p-1).
\]

Công thức thứ hai cần \(\gcd(e,p-1)=1\). Nhân hai vế với \(e\), rồi chuyển hạng, ta có \(sS_1+eS_2\equiv D\pmod{p-1}\). Victor kiểm tra bằng cách tính

\[
v^{S_1}S_1^{S_2}
=(g^s)^{S_1}(g^e)^{S_2}
=g^{sS_1+eS_2}
\equiv g^D\pmod p.
\]

Phép kiểm tra hoạt động vì nó tái tạo **cùng số mũ theo chu kỳ \(p-1\)** từ các giá trị công khai và chữ ký.

Với **DSA**, nhóm con có cấp \(q\). Thần dùng ký hiệu chuẩn \(x\) cho khóa riêng, \(y=g^x\bmod p\) cho khóa công khai, \(k\) cho số bí mật của lần ký và \(z\) cho đại diện lấy từ bản băm. Slide 6 có những dòng sai môđun. Ví dụ tính tay sau cho thấy cụ thể nên lấy dư ở đâu:

1. Chọn \(p=23,q=11,g=2\), với \(x=3,\ y=8\). Lấy \(z=9,k=4\).
2. Tính \(r=(2^4\bmod23)\bmod11=16\bmod11=5\).
3. Vì \(4^{-1}\equiv3\pmod{11}\), thành phần thứ hai là \(s\equiv3(9+3\cdot5)=72\equiv6\pmod{11}\).
4. Bên kiểm tra tính \(w=s^{-1}\equiv2\pmod{11}\), rồi \(u_1=zw\bmod11=7\) và \(u_2=rw\bmod11=10\).
5. Tính \((2^7\cdot8^{10}\bmod23)\bmod11\). Trong ngoặc là \(2^{37}\bmod23=2^4\bmod23=16\), vì \(2\) có cấp \(11\). Lấy tiếp modulo \(11\) cho \(5=r\).

Điểm mấu chốt là \(u_1+xu_2\equiv(z+xr)s^{-1}\equiv k\pmod q\). Vì thế phép xác minh tái tạo \(g^k\) trong nhóm, rồi rút gọn để so với \(r\). [Crypto_Lecture5.pptx, slide 5–6](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture5.pptx>), [FIPS 186-4, mục 4.6–4.7](https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.186-4.pdf#page=29)

## Bài 6 · Hàm băm, bộ sinh số giả ngẫu nhiên và MAC

### Slide 2–5 · Hàm băm giữ lại gì từ thông điệp?

Một hàm băm nhận dữ liệu \(D\) và xuất \(h=H(D)\) có độ dài cố định. Hai tài liệu dài khác nhau vẫn cho hai đầu ra cùng **độ dài**. Vì có vô hạn thông điệp và hữu hạn đầu ra, có những thông điệp khác nhau cho cùng giá trị băm.

Để hiểu hai tính chất trên slide, hãy nhìn vào **dữ liệu đề bài cho sẵn**:

- **Kháng tiền ảnh**. Đề cho giá trị đích \(h\), rồi yêu cầu tìm một thông điệp \(D\) có \(H(D)=h\).
- **Kháng va chạm**. Đề cho phép chọn cả hai thông điệp \(D_1,D_2\), rồi yêu cầu chúng khác nhau nhưng có cùng giá trị băm.

Slide 3 cho trực giác về cách đọc thông điệp dài. Chia nó thành \(D_1,D_2,\ldots,D_k\), bắt đầu ở trạng thái \(H_0\) và xử lý từng khối để tạo \(H_1,H_2,\ldots,H_k\). Mỗi trạng thái mới tiếp nhận thông tin qua khối hiện tại và trạng thái đi từ khối trước.

Slide 5 mô tả SHA-1 theo cấu trúc này. Sau khi đệm, thông điệp được chia thành các khối 512 bit. Mỗi khối có 16 từ 32 bit vì \(16\cdot32=512\). Từ đó thuật toán tạo lịch 80 từ, chạy 80 vòng với năm biến làm việc, rồi cập nhật trạng thái trước khi đọc khối sau. Năm từ 32 bit cuối cùng nối lại thành \(5\cdot32=160\) bit. Một điểm dễ đọc nhầm trên slide là năm biến làm việc được khởi tạo từ trạng thái **một lần ở đầu mỗi khối**. Các vòng sau tiếp tục dùng giá trị vừa cập nhật. [Crypto_Lecture6.pptx, slide 2–5](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture6.pptx>), [NIST FIPS 180-4, mục 6.1](https://csrc.nist.gov/files/pubs/fips/180-4/final/docs/fips180-4.pdf#page=24)

### Slide 6–9 · Phân biệt seed, đầu ra ngẫu nhiên và thẻ xác thực

**Seed** là dữ liệu đầu vào để khởi tạo bộ sinh giả ngẫu nhiên. Slide minh họa bằng \(R_i=F(i,S)\), với \(S\) là seed và \(i\) là chỉ số khối. Ta nối \(R_0,R_1,\ldots\) để được chuỗi đầu ra. Cùng seed và cùng điều kiện khởi tạo cho cùng chuỗi. Đây là tính xác định của bộ sinh.

Chữ **C** trong **CSPRNG** là *cryptographically secure*. Slide 8 mô tả yêu cầu bằng một phép thử tưởng tượng. Cho người quan sát xem các bit đã phát ra rồi yêu cầu đoán bit tiếp theo. Trong mô hình bảo mật, người quan sát chỉ được có lợi thế không đáng kể so với đoán ngẫu nhiên. Cũng cần tách hai tình huống khi đọc slide: người ngoài thấy **đầu ra**, hoặc người ngoài biết **trạng thái bên trong**. Trạng thái là thông tin bộ sinh giữ để tạo các giá trị tiếp theo. Hai tình huống dẫn đến các yêu cầu bảo vệ khác nhau.

**MAC** ở cuối slide giải một bài toán riêng. Giả sử Alice và Bob có khóa chung \(K\). Alice gửi \(M=\) `chuyen 100` kèm thẻ \(T=\operatorname{MAC}_K(M)\). Khi nhận, Bob dùng \(K\) và nội dung nhận được để kiểm tra \(T\). Nếu nội dung nhận được là `chuyen 900` nhưng thẻ vẫn là \(T\) của thông điệp cũ, phép kiểm tra của MAC được thiết kế để từ chối. Ở slide 9, biểu thức \(C_i=M_i\oplus R_i\) mô tả phép XOR với dòng khóa. Công thức MAC cần bước tạo và kiểm tra **thẻ xác thực**, như trong HMAC. [Crypto_Lecture6.pptx, slide 6–9](</Users/liltommy/Desktop/Study/cryptography/Bài giảng (Slide PDF)/Crypto_Lecture6.pptx>), [RFC 2104](https://www.rfc-editor.org/rfc/rfc2104.html)

Khi làm bài, Bệ hạ có thể xác định công cụ bằng câu hỏi **“Đầu ra cần là gì, và ai giữ khóa?”**

| Đầu ra cần có | Công cụ trong slide | Khóa dùng ở bước chính |
|---|---|---|
| Bản mã phục hồi được thành bản rõ | Mã hóa | Khóa chung, hoặc cặp khóa công khai và khóa riêng |
| Giá trị bí mật chung do hai bên tự tính | DH hoặc ECDH | Mỗi bên giữ một bí mật riêng |
| Chuỗi đại diện có độ dài cố định | Hàm băm | Hàm băm thông thường không cần khóa |
| Chữ ký mà bên khác có thể kiểm tra | Chữ ký số | Khóa riêng để ký, khóa công khai để kiểm tra |
| Thẻ xác thực giữa các bên có khóa chung | MAC | Cùng khóa bí mật để tạo và kiểm tra thẻ |