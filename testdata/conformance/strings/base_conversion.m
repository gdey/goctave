% number base conversions
disp(dec2bin(5));
disp(dec2bin(5, 8));
printf("%d\n", bin2dec('101'));
disp(dec2hex(255));
printf("%d\n", hex2dec('FF'));
printf("%d\n", hex2dec('ff'));
disp(dec2base(10, 3));
printf("%d\n", base2dec('101', 3));
disp(dec2bin(0));
disp(dec2hex(4095));
disp(dec2bin(255));
printf("%d\n", bin2dec('11111111'));
disp(dec2hex(255, 4));
disp(dec2base(255, 16));
disp(class(dec2bin(5)));
printf("%d\n", bin2dec(dec2bin(1234)));
printf("%d\n", hex2dec('7FFF'));
